// 负责消息提交、幂等处理和初始 Run 创建。
package chat

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (r *GormRepository) StartChat(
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
) (*SubmitRecord, error) {
	var result *SubmitRecord
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		duplicate, err := findSubmitByIdempotency(tx, userID, idempotencyKey)
		if err != nil {
			return err
		}
		if duplicate != nil {
			// 默认标题会被异步生成或用户重命名替换，不能作为原始提交身份的一部分。
			if !sameSubmitIntent(duplicate, chatID, messageID, modelID, content, format) ||
				(title != firstRunes(content, 30) && duplicate.Chat.Title != title) {
				return ErrRepositoryIdempotencyConflict
			}
			duplicate.Duplicate = true
			result = duplicate
			return nil
		}

		var existingCount int64
		if err := tx.Model(&Chat{}).
			Where("id = ?", chatID).
			Count(&existingCount).Error; err != nil {
			return fmt.Errorf("check chat id: %w", err)
		}
		if existingCount > 0 {
			return ErrRepositoryChatAlreadyExists
		}

		chat := Chat{
			ID:        chatID,
			UserID:    userID,
			Title:     title,
			CreatedAt: now,
			UpdatedAt: now,
		}
		if err := tx.Create(&chat).Error; err != nil {
			return fmt.Errorf("create chat: %w", err)
		}

		record, err := createRunRecord(
			tx,
			chat,
			messageID,
			idempotencyKey,
			modelID,
			content,
			format,
			now,
		)
		if err != nil {
			return err
		}
		result = record
		return nil
	})
	if err != nil {
		if uniqueViolationConstraint(err) != "" {
			duplicate, lookupErr := findSubmitByIdempotency(
				r.db.WithContext(ctx),
				userID,
				idempotencyKey,
			)
			if lookupErr != nil {
				return nil, lookupErr
			}
			if duplicate != nil &&
				sameSubmitIntent(duplicate, chatID, messageID, modelID, content, format) &&
				(title == firstRunes(content, 30) || duplicate.Chat.Title == title) {
				duplicate.Duplicate = true
				return duplicate, nil
			}
			switch uniqueViolationConstraint(err) {
			case "chats_pkey":
				return nil, ErrRepositoryChatAlreadyExists
			case "messages_pkey":
				return nil, ErrRepositoryMessageIDConflict
			default:
				return nil, ErrRepositoryIdempotencyConflict
			}
		}
		return nil, err
	}
	return result, nil
}

func (r *GormRepository) Submit(
	ctx context.Context,
	userID uuid.UUID,
	chatID uuid.UUID,
	messageID uuid.UUID,
	idempotencyKey string,
	modelID string,
	content string,
	format TextFormat,
	now time.Time,
) (*SubmitRecord, error) {
	var result *SubmitRecord

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 锁定 Chat 可以串行化同一 Chat 的并发提交。
		var lockedChat Chat
		err := tx.
			Clauses(clause.Locking{Strength: "UPDATE", Options: "NOWAIT"}).
			Where("id = ? AND user_id = ?", chatID, userID).
			First(&lockedChat).Error
		if isChatLockBusy(err) {
			return ErrRepositoryRunActive
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrRepositoryChatNotFound
		}
		if err != nil {
			return fmt.Errorf("lock chat: %w", err)
		}

		duplicate, err := findSubmitByIdempotency(
			tx,
			userID,
			idempotencyKey,
		)
		if err != nil {
			return err
		}
		if duplicate != nil {
			if !sameSubmitIntent(duplicate, chatID, messageID, modelID, content, format) {
				return ErrRepositoryIdempotencyConflict
			}
			duplicate.Duplicate = true
			result = duplicate
			return nil
		}

		var activeCount int64
		if err := tx.Model(&Run{}).
			Where(
				"chat_id = ? AND status IN ?",
				chatID,
				[]RunStatus{
					RunStatusPending,
					RunStatusRunning,
					RunStatusWaitingUser,
				},
			).
			Count(&activeCount).Error; err != nil {
			return fmt.Errorf("check active run: %w", err)
		}
		if activeCount > 0 {
			return ErrRepositoryRunActive
		}

		record, err := createRunRecord(
			tx,
			lockedChat,
			messageID,
			idempotencyKey,
			modelID,
			content,
			format,
			now,
		)
		if err != nil {
			return err
		}
		result = record
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func findSubmitByIdempotency(
	tx *gorm.DB,
	userID uuid.UUID,
	idempotencyKey string,
) (*SubmitRecord, error) {
	var run Run
	err := tx.
		Where(
			"user_id = ? AND idempotency_key = ?",
			userID,
			idempotencyKey,
		).
		First(&run).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find idempotent run: %w", err)
	}
	var chat Chat
	if err := tx.First(&chat, "id = ?", run.ChatID).Error; err != nil {
		return nil, fmt.Errorf("load idempotent chat: %w", err)
	}

	var userMessage Message
	if err := tx.First(&userMessage, "id = ?", run.InputMessageID).Error; err != nil {
		return nil, fmt.Errorf("load idempotent user message: %w", err)
	}
	var assistantMessage Message
	if err := tx.First(
		&assistantMessage,
		"id = ?",
		run.OutputMessageID,
	).Error; err != nil {
		return nil, fmt.Errorf("load idempotent assistant message: %w", err)
	}

	return &SubmitRecord{
		Chat:             chat,
		Run:              run,
		UserMessage:      userMessage,
		AssistantMessage: assistantMessage,
	}, nil
}

func createRunRecord(
	tx *gorm.DB,
	chat Chat,
	messageID uuid.UUID,
	idempotencyKey string,
	modelID string,
	content string,
	format TextFormat,
	now time.Time,
) (*SubmitRecord, error) {
	runID := uuid.New()
	userMessage := Message{
		ID:            messageID,
		ChatID:        chat.ID,
		Role:          MessageRoleUser,
		Status:        MessageStatusCompleted,
		Content:       content,
		ContentFormat: format,
		CreatedAt:     now,
		UpdatedAt:     now,
		CompletedAt:   timePointer(now),
	}
	assistantCreatedAt := now.Add(time.Microsecond)
	assistantMessage := Message{
		ID:            uuid.New(),
		ChatID:        chat.ID,
		Role:          MessageRoleAssistant,
		Status:        MessageStatusPending,
		Content:       "",
		ContentFormat: TextFormatMarkdown,
		CreatedAt:     assistantCreatedAt,
		UpdatedAt:     assistantCreatedAt,
	}

	if err := tx.Create(&userMessage).Error; err != nil {
		if uniqueViolationConstraint(err) != "" {
			return nil, ErrRepositoryMessageIDConflict
		}
		return nil, fmt.Errorf("create user message: %w", err)
	}
	if err := tx.Create(&assistantMessage).Error; err != nil {
		return nil, fmt.Errorf("create assistant message: %w", err)
	}

	run := Run{
		ID:              runID,
		ChatID:          chat.ID,
		UserID:          chat.UserID,
		ModelID:         modelID,
		InputMessageID:  userMessage.ID,
		OutputMessageID: assistantMessage.ID,
		Status:          RunStatusPending,
		IdempotencyKey:  idempotencyKey,
		LastSeq:         0,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := tx.Create(&run).Error; err != nil {
		switch uniqueViolationConstraint(err) {
		case "runs_one_active_per_chat":
			return nil, ErrRepositoryRunActive
		case "runs_idempotency_unique":
			return nil, ErrRepositoryIdempotencyConflict
		}
		return nil, fmt.Errorf("create run: %w", err)
	}

	if err := tx.Model(&Message{}).
		Where("id IN ?", []uuid.UUID{userMessage.ID, assistantMessage.ID}).
		Update("run_id", runID).Error; err != nil {
		return nil, fmt.Errorf("link messages to run: %w", err)
	}
	userMessage.RunID = &runID
	assistantMessage.RunID = &runID

	if err := tx.Model(&Chat{}).
		Where("id = ?", chat.ID).
		Update("updated_at", now).Error; err != nil {
		return nil, fmt.Errorf("touch chat: %w", err)
	}
	chat.UpdatedAt = now

	return &SubmitRecord{
		Chat:             chat,
		Run:              run,
		UserMessage:      userMessage,
		AssistantMessage: assistantMessage,
	}, nil
}

func sameSubmitIntent(
	record *SubmitRecord,
	chatID uuid.UUID,
	messageID uuid.UUID,
	modelID string,
	content string,
	format TextFormat,
) bool {
	return record.Run.ChatID == chatID &&
		record.UserMessage.ID == messageID &&
		record.Run.ModelID == modelID &&
		record.UserMessage.Content == content &&
		record.UserMessage.ContentFormat == format
}
