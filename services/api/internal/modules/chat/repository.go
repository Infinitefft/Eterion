// 负责仓库定义、会话 CRUD 和一致性快照读取。
package chat

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrRepositoryChatNotFound        = errors.New("chat not found")
	ErrRepositoryRunNotFound         = errors.New("run not found")
	ErrRepositoryRunActive           = errors.New("chat already has an active run")
	ErrRepositoryInvalidRunState     = errors.New("invalid run state")
	ErrRepositoryIdempotencyConflict = errors.New("idempotency key belongs to another chat")
	ErrRepositoryChatAlreadyExists   = errors.New("chat already exists")
	ErrRepositoryMessageIDConflict   = errors.New("message id is already in use")
)

type SubmitRecord struct {
	Chat             Chat
	Run              Run
	UserMessage      Message
	AssistantMessage Message
	Duplicate        bool
}

type RunExecution struct {
	Run           Run
	OutputMessage Message
}

type ToolFailure struct {
	ToolCallID string
	Seq        int64
	Error      ProtocolError
}

type ThinkingTerminal struct {
	ID            string
	Seq           int64
	Content       string
	ContentOffset *int
}

type EndRunResult struct {
	ThinkingTerminals []ThinkingTerminal
	PreviousStatus    RunStatus
	ToolFailures      []ToolFailure
	MessageSeq        int64
	StatusSeq         int64
}

// Repository 让 Service 和 RunManager 不依赖 GORM 的具体写法，方便后续测试。
type Repository interface {
	CreateChat(ctx context.Context, chat *Chat) error
	ListChats(ctx context.Context, userID uuid.UUID) ([]Chat, error)
	FindChatOwned(ctx context.Context, userID, chatID uuid.UUID) (*Chat, error)
	UpdateChatTitle(
		ctx context.Context,
		userID uuid.UUID,
		chatID uuid.UUID,
		title string,
		now time.Time,
	) (*Chat, error)
	DeleteChat(ctx context.Context, userID, chatID uuid.UUID) error
	Snapshot(ctx context.Context, userID, chatID uuid.UUID) (*Chat, []Message, []Run, []AgentBlock, error)
	StartChat(
		ctx context.Context,
		userID uuid.UUID,
		chatID uuid.UUID,
		messageID uuid.UUID,
		idempotencyKey string,
		modelID string,
		title string,
		content string,
		format TextFormat,
		now time.Time,
	) (*SubmitRecord, error)
	Submit(
		ctx context.Context,
		userID uuid.UUID,
		chatID uuid.UUID,
		messageID uuid.UUID,
		idempotencyKey string,
		modelID string,
		content string,
		format TextFormat,
		now time.Time,
	) (*SubmitRecord, error)
	FindRunOwned(
		ctx context.Context,
		userID uuid.UUID,
		chatID uuid.UUID,
		runID uuid.UUID,
	) (*Run, error)
	LoadRunExecution(ctx context.Context, runID uuid.UUID) (*RunExecution, error)
	ReserveSubmitEvents(ctx context.Context, runID uuid.UUID) ([3]int64, error)
	NextSeq(
		ctx context.Context,
		runID uuid.UUID,
		allowed []RunStatus,
		now time.Time,
	) (int64, error)
	TransitionRun(
		ctx context.Context,
		runID uuid.UUID,
		allowed []RunStatus,
		next RunStatus,
		now time.Time,
	) (RunStatus, int64, error)
	StartMessage(
		ctx context.Context,
		runID uuid.UUID,
		messageID uuid.UUID,
		format TextFormat,
		now time.Time,
	) (int64, error)
	AppendContent(
		ctx context.Context,
		runID uuid.UUID,
		messageID uuid.UUID,
		delta string,
		parts json.RawMessage,
		eventCount int,
		now time.Time,
	) (int64, error)
	CompleteRun(
		ctx context.Context,
		runID uuid.UUID,
		messageID uuid.UUID,
		fullText string,
		parts json.RawMessage,
		format TextFormat,
		agentContext json.RawMessage,
		now time.Time,
	) (int64, int64, error)
	EndRun(
		ctx context.Context,
		runID uuid.UUID,
		messageID uuid.UUID,
		status RunStatus,
		code string,
		message string,
		retryable bool,
		now time.Time,
	) (EndRunResult, error)
	SaveThinking(ctx context.Context, runID uuid.UUID, blockID, content, status string, contentOffset *int, now time.Time) (int64, error)
	SaveTool(ctx context.Context, runID uuid.UUID, blockID, status string, data toolBlockData, now time.Time) (int64, error)
}

type GormRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *GormRepository {
	return &GormRepository{db: db}
}

func (r *GormRepository) CreateChat(
	ctx context.Context,
	chat *Chat,
) error {
	if err := r.db.WithContext(ctx).Create(chat).Error; err != nil {
		return fmt.Errorf("create chat: %w", err)
	}
	return nil
}

func (r *GormRepository) ListChats(
	ctx context.Context,
	userID uuid.UUID,
) ([]Chat, error) {
	var chats []Chat
	if err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("updated_at DESC").
		Find(&chats).Error; err != nil {
		return nil, fmt.Errorf("list chats: %w", err)
	}
	return chats, nil
}

func (r *GormRepository) FindChatOwned(
	ctx context.Context,
	userID uuid.UUID,
	chatID uuid.UUID,
) (*Chat, error) {
	var chat Chat
	err := r.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", chatID, userID).
		First(&chat).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrRepositoryChatNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find chat: %w", err)
	}
	return &chat, nil
}

func (r *GormRepository) UpdateChatTitle(
	ctx context.Context,
	userID uuid.UUID,
	chatID uuid.UUID,
	title string,
	now time.Time,
) (*Chat, error) {
	return r.updateChatTitle(ctx, userID, chatID, title, now, nil)
}

// 生成期间用户可能已重命名；在同一行锁内比较，不能先读标题再无条件覆盖。
func (r *GormRepository) UpdateGeneratedTitle(ctx context.Context, userID, chatID uuid.UUID, expectedTitle, title string, now time.Time) (*Chat, error) {
	return r.updateChatTitle(ctx, userID, chatID, title, now, &expectedTitle)
}

func (r *GormRepository) updateChatTitle(ctx context.Context, userID, chatID uuid.UUID, title string, now time.Time, expectedTitle *string) (*Chat, error) {
	var chat Chat
	updated := false
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		err := tx.
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND user_id = ?", chatID, userID).
			First(&chat).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrRepositoryChatNotFound
		}
		if err != nil {
			return fmt.Errorf("lock chat for title update: %w", err)
		}
		if expectedTitle != nil && chat.Title != *expectedTitle {
			return nil
		}

		// GORM 的 Updates 也会回写 chat，先固定序号，避免写库后再次自增造成事件缺口。
		nextSeq := chat.LastSeq + 1
		if err := tx.Model(&chat).Updates(map[string]any{
			"title":      title,
			"last_seq":   nextSeq,
			"updated_at": now,
		}).Error; err != nil {
			return fmt.Errorf("update chat title: %w", err)
		}
		chat.Title = title
		chat.LastSeq = nextSeq
		chat.UpdatedAt = now
		updated = true
		return nil
	})
	if err != nil {
		return nil, err
	}
	if !updated {
		return nil, nil
	}
	return &chat, nil
}

func (r *GormRepository) DeleteChat(
	ctx context.Context,
	userID uuid.UUID,
	chatID uuid.UUID,
) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var chat Chat
		err := tx.
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND user_id = ?", chatID, userID).
			First(&chat).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrRepositoryChatNotFound
		}
		if err != nil {
			return fmt.Errorf("lock chat for deletion: %w", err)
		}

		var activeRunCount int64
		if err := tx.Model(&Run{}).
			Where(
				"chat_id = ? AND status IN ?",
				chatID,
				[]RunStatus{RunStatusPending, RunStatusRunning, RunStatusWaitingUser},
			).
			Count(&activeRunCount).Error; err != nil {
			return fmt.Errorf("check active runs before deleting chat: %w", err)
		}
		if activeRunCount > 0 {
			return ErrRepositoryRunActive
		}

		// runs 引用 messages，按依赖顺序显式删除，避免 RESTRICT 外键阻止级联。
		if err := tx.Where("chat_id = ?", chatID).Delete(&Run{}).Error; err != nil {
			return fmt.Errorf("delete chat runs: %w", err)
		}
		if err := tx.Where("chat_id = ?", chatID).Delete(&Message{}).Error; err != nil {
			return fmt.Errorf("delete chat messages: %w", err)
		}
		if err := tx.Delete(&chat).Error; err != nil {
			return fmt.Errorf("delete chat: %w", err)
		}
		return nil
	})
}

func (r *GormRepository) Snapshot(
	ctx context.Context,
	userID uuid.UUID,
	chatID uuid.UUID,
) (*Chat, []Message, []Run, []AgentBlock, error) {
	var chat Chat
	var messages []Message
	var runs []Run
	var blocks []AgentBlock
	// The cursor and entities must describe the same committed view, otherwise
	// resuming after the snapshot can append a delta already present in content.
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		err := tx.Where("id = ? AND user_id = ?", chatID, userID).First(&chat).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrRepositoryChatNotFound
		}
		if err != nil {
			return fmt.Errorf("find chat: %w", err)
		}
		// 前端历史只读取展示字段，避免每条回答的完整上下文拖慢快照加载。
		if err := tx.Omit("AgentContext").Where("chat_id = ?", chatID).
			Order("created_at ASC, id ASC").Find(&messages).Error; err != nil {
			return fmt.Errorf("load chat messages: %w", err)
		}
		if err := tx.Where("chat_id = ? AND user_id = ?", chatID, userID).
			Order("created_at ASC, id ASC").Find(&runs).Error; err != nil {
			return fmt.Errorf("load chat runs: %w", err)
		}
		if err := tx.Where("chat_id = ?", chatID).
			Order("sequence ASC, id ASC").Find(&blocks).Error; err != nil {
			return fmt.Errorf("load chat agent blocks: %w", err)
		}
		return nil
	}, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return nil, nil, nil, nil, err
	}

	return &chat, messages, runs, blocks, nil
}

func uniqueViolationConstraint(err error) string {
	var pgError *pgconn.PgError
	if !errors.As(err, &pgError) || pgError.Code != "23505" {
		return ""
	}
	return pgError.ConstraintName
}

func timePointer(value time.Time) *time.Time {
	return &value
}
