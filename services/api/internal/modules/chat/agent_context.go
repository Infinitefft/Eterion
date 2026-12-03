package chat

import (
	"context"
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/Infinitefft/Eterion/services/api/internal/agent"
	"github.com/Infinitefft/Eterion/services/api/internal/shared/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type historyMessage struct {
	ID      uuid.UUID     `json:"id"`
	Role    MessageRole   `json:"role"`
	Status  MessageStatus `json:"status"`
	Content string        `json:"content"`
}

type historyPage struct {
	InputMessageCreatedAt int64            `json:"input_message_created_at"`
	SessionStartedAt      int64            `json:"session_started_at"`
	AgentContext          json.RawMessage  `json:"agent_context,omitempty"`
	Messages              []historyMessage `json:"messages"`
	NextCursor            *string          `json:"next_cursor"`
}

// Only an active Run's bearer capability can read its history. The capability
// is sent privately to Node and disappears when RunManager removes the Run.
func RegisterHistoryRoute(engine *gin.Engine, runs *RunManager, repository *GormRepository) {
	engine.GET("/internal/agent/runs/:id/messages", func(c *gin.Context) {
		runID, err := uuid.Parse(c.Param("id"))
		if err != nil {
			c.Status(http.StatusBadRequest)
			return
		}
		token, bearer := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
		runs.mu.Lock()
		active, exists := runs.active[runID]
		runs.mu.Unlock()
		if !bearer || !exists || subtle.ConstantTimeCompare([]byte(token), []byte(active.historyToken)) != 1 {
			c.Status(http.StatusUnauthorized)
			return
		}
		cursor := uuid.Nil
		if raw := c.Query("after"); raw != "" {
			cursor, err = uuid.Parse(raw)
			if err != nil {
				c.Status(http.StatusBadRequest)
				return
			}
		}
		page, err := repository.readHistoryPage(c.Request.Context(), active.run, cursor, c.Query("context") == "1")
		if err != nil {
			if errors.Is(err, ErrRepositoryChatNotFound) {
				c.Status(http.StatusNotFound)
			} else {
				runs.logger.Error("read conversation history", "run_id", runID, "error", err)
				c.Status(http.StatusInternalServerError)
			}
			return
		}
		c.JSON(http.StatusOK, page)
	})
}

// Return raw facts, including status. Model-context selection belongs to Node.
// The input message bounds every page so later turns cannot enter this Run.
func (r *GormRepository) readHistoryPage(ctx context.Context, run Run, cursor uuid.UUID, includeContext ...bool) (*historyPage, error) {
	chat, err := r.FindChatOwned(ctx, run.UserID, run.ChatID)
	if err != nil {
		return nil, err
	}
	var anchor Message
	if err := r.db.WithContext(ctx).Where("id = ? AND chat_id = ?", run.InputMessageID, run.ChatID).First(&anchor).Error; err != nil {
		return nil, err
	}
	query := r.db.WithContext(ctx).Model(&Message{}).
		Where("chat_id = ? AND (created_at, id) <= (?, ?)", run.ChatID, anchor.CreatedAt, anchor.ID)
	var saved json.RawMessage
	if cursor == uuid.Nil && len(includeContext) > 0 && includeContext[0] {
		var latest Message
		err := r.db.WithContext(ctx).Where("chat_id = ? AND role = ? AND status = ? AND agent_context IS NOT NULL AND (created_at, id) < (?, ?)",
			run.ChatID, MessageRoleAssistant, MessageStatusCompleted, anchor.CreatedAt, anchor.ID).
			Order("created_at DESC, id DESC").First(&latest).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
		if err == nil {
			saved = latest.AgentContext
			query = query.Where("(created_at, id) > (?, ?)", latest.CreatedAt, latest.ID)
		}
	}
	if cursor != uuid.Nil {
		var after Message
		if err := r.db.WithContext(ctx).Where("id = ? AND chat_id = ?", cursor, run.ChatID).First(&after).Error; err != nil {
			return nil, ErrRepositoryChatNotFound
		}
		query = query.Where("(created_at, id) > (?, ?)", after.CreatedAt, after.ID)
	}
	const pageSize = 100
	var rows []Message
	if err := query.Omit("AgentContext").Order("created_at ASC, id ASC").Limit(pageSize + 1).Find(&rows).Error; err != nil {
		return nil, err
	}
	page := &historyPage{InputMessageCreatedAt: anchor.CreatedAt.UnixMilli(), SessionStartedAt: chat.CreatedAt.UnixMilli(), AgentContext: saved, Messages: make([]historyMessage, 0, len(rows))}
	if len(rows) > pageSize {
		rows = rows[:pageSize]
		cursor := rows[len(rows)-1].ID.String()
		page.NextCursor = &cursor
	}
	for _, row := range rows {
		page.Messages = append(page.Messages, historyMessage{ID: row.ID, Role: row.Role, Status: row.Status, Content: row.Content})
	}
	return page, nil
}

func (h *Handler) RegisterCompactionRoute(api *gin.RouterGroup, auth gin.HandlerFunc, repository *GormRepository, compactor agent.ContextCompactor) {
	api.POST("/chat/:id/context/compact", auth, func(c *gin.Context) {
		identity, chatID, ok := h.identityAndChatID(c)
		if !ok {
			return
		}
		var request struct {
			ModelID string `json:"model_id"`
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
		if err := c.ShouldBindJSON(&request); err != nil {
			h.writeError(c, invalidEnvelope("请求体必须是 JSON 对象"))
			return
		}
		modelID, ok := h.models.ResolveModelID(request.ModelID)
		if !ok {
			h.writeError(c, invalidEnvelope("所选模型不可用"))
			return
		}
		result, err := repository.compactContext(c.Request.Context(), identity.UserID, chatID, modelID, compactor)
		switch {
		case errors.Is(err, ErrRepositoryChatNotFound):
			h.writeError(c, newBusinessError(ErrorChatNotFound, "会话不存在或无权访问", false, http.StatusNotFound))
		case errors.Is(err, ErrRepositoryRunActive):
			h.writeError(c, newBusinessError("CONTEXT_BUSY", "会话正在运行或压缩，请稍后重试", true, http.StatusConflict))
		case err != nil:
			h.logger.Warn("context compaction failed", "chat_id", chatID)
			h.writeError(c, newBusinessError("COMPACTION_FAILED", "压缩失败，原有上下文未修改", true, http.StatusBadGateway))
		default:
			response.JSON(c, http.StatusOK, gin.H{"changed": result.Changed, "truncated": result.Truncated})
		}
	})
}

// 复用提交消息时的 Chat 行锁，压缩期间不允许新 Run 或第二次压缩覆盖上下文。
// 个人项目采用一个有超时的事务，无需额外锁表或分布式基础设施。
func (r *GormRepository) compactContext(ctx context.Context, userID, chatID uuid.UUID, modelID string, compactor agent.ContextCompactor) (*agent.CompactResult, error) {
	result := &agent.CompactResult{}
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var chat Chat
		err := tx.Clauses(clause.Locking{Strength: "UPDATE", Options: "NOWAIT"}).
			Where("id = ? AND user_id = ?", chatID, userID).First(&chat).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrRepositoryChatNotFound
		}
		if isChatLockBusy(err) {
			return ErrRepositoryRunActive
		}
		if err != nil {
			return err
		}
		var active int64
		if err := tx.Model(&Run{}).Where("chat_id = ? AND status IN ?", chatID,
			[]RunStatus{RunStatusPending, RunStatusRunning, RunStatusWaitingUser}).Count(&active).Error; err != nil {
			return err
		}
		if active > 0 {
			return ErrRepositoryRunActive
		}
		// 覆盖边界固定在最后一条成功的 assistant，不包含它之后的失败轮次或用户输入。
		var target Message
		err = tx.Where("chat_id = ? AND role = ? AND status = ?", chatID, MessageRoleAssistant, MessageStatusCompleted).
			Order("created_at DESC, id DESC").First(&target).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		var latest Message
		err = tx.Where("chat_id = ? AND role = ? AND status = ? AND agent_context IS NOT NULL AND (created_at, id) <= (?, ?)",
			chatID, MessageRoleAssistant, MessageStatusCompleted, target.CreatedAt, target.ID).
			Order("created_at DESC, id DESC").First(&latest).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		input := agent.CompactInput{SessionStartedAt: chat.CreatedAt.UnixMilli(), ModelID: modelID, AgentContext: latest.AgentContext, History: []agent.ContextHistoryMessage{}}
		query := tx.Omit("AgentContext").Where("chat_id = ? AND (created_at, id) <= (?, ?)", chatID, target.CreatedAt, target.ID)
		if latest.ID != uuid.Nil {
			query = query.Where("(created_at, id) > (?, ?)", latest.CreatedAt, latest.ID)
		}
		var rows []Message
		if err := query.Order("created_at ASC, id ASC").Find(&rows).Error; err != nil {
			return err
		}
		for _, row := range rows {
			input.History = append(input.History, agent.ContextHistoryMessage{ID: row.ID.String(), Role: string(row.Role), Status: string(row.Status), Content: row.Content})
		}
		result, err = compactor.Compact(ctx, input)
		if err != nil {
			return err
		}
		if !result.Changed {
			return nil
		}
		return tx.Model(&Message{}).Where("id = ?", target.ID).Update("agent_context", result.AgentContext).Error
	})
	return result, err
}

func isChatLockBusy(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "55P03"
}

func (h *Handler) RegisterContextUsageRoute(api *gin.RouterGroup, auth gin.HandlerFunc, repository *GormRepository, reader agent.ContextUsageReader) {
	api.GET("/chat/:id/context/usage", auth, func(c *gin.Context) {
		identity, chatID, ok := h.identityAndChatID(c)
		if !ok {
			return
		}
		modelID, ok := h.models.ResolveModelID(c.Query("model_id"))
		if !ok {
			h.writeError(c, invalidEnvelope("所选模型不可用"))
			return
		}
		input, err := repository.readContextUsageInput(c.Request.Context(), identity.UserID, chatID, modelID)
		if errors.Is(err, ErrRepositoryChatNotFound) {
			h.writeError(c, newBusinessError(ErrorChatNotFound, "会话不存在或无权访问", false, http.StatusNotFound))
			return
		}
		if errors.Is(err, ErrRepositoryRunActive) {
			h.writeError(c, newBusinessError("CONTEXT_BUSY", "回答生成中，请在完成后查看上下文余量", true, http.StatusConflict))
			return
		}
		var usage *agent.ContextUsage
		if err == nil {
			usage, err = reader.ReadContextUsage(c.Request.Context(), input)
		}
		if err != nil {
			h.logger.Warn("context usage unavailable", "chat_id", chatID)
			h.writeError(c, newBusinessError("CONTEXT_USAGE_FAILED", "上下文余量读取失败，请稍后重试", true, http.StatusBadGateway))
			return
		}
		response.JSON(c, http.StatusOK, usage)
	})
}

func (r *GormRepository) readContextUsageInput(ctx context.Context, userID, chatID uuid.UUID, modelID string) (agent.CompactInput, error) {
	input := agent.CompactInput{ModelID: modelID, History: []agent.ContextHistoryMessage{}}
	// 快照和增量历史在同一数据库视图读取，避免压缩或新回复造成重复计数。
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var chat Chat
		if err := tx.Where("id = ? AND user_id = ?", chatID, userID).First(&chat).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrRepositoryChatNotFound
			}
			return err
		}
		input.SessionStartedAt = chat.CreatedAt.UnixMilli()
		var active int64
		if err := tx.Model(&Run{}).Where("chat_id = ? AND status IN ?", chatID,
			[]RunStatus{RunStatusPending, RunStatusRunning, RunStatusWaitingUser}).Count(&active).Error; err != nil {
			return err
		}
		if active > 0 {
			return ErrRepositoryRunActive
		}
		var latest Message
		err := tx.Where("chat_id = ? AND role = ? AND status = ? AND agent_context IS NOT NULL",
			chatID, MessageRoleAssistant, MessageStatusCompleted).Order("created_at DESC, id DESC").First(&latest).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		query := tx.Omit("AgentContext").Where("chat_id = ?", chatID)
		if latest.ID != uuid.Nil {
			input.AgentContext = latest.AgentContext
			query = query.Where("(created_at, id) > (?, ?)", latest.CreatedAt, latest.ID)
		}
		var rows []Message
		if err := query.Order("created_at ASC, id ASC").Find(&rows).Error; err != nil {
			return err
		}
		for _, row := range rows {
			input.History = append(input.History, agent.ContextHistoryMessage{ID: row.ID.String(), Role: string(row.Role), Status: string(row.Status), Content: row.Content})
		}
		return nil
	}, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	return input, err
}
