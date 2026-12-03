// 负责 Run、消息内容与 Agent 过程数据的事务保存及序号分配。
package chat

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (r *GormRepository) FindRunOwned(
	ctx context.Context,
	userID uuid.UUID,
	chatID uuid.UUID,
	runID uuid.UUID,
) (*Run, error) {
	var run Run
	err := r.db.WithContext(ctx).
		Where(
			"id = ? AND user_id = ? AND chat_id = ?",
			runID,
			userID,
			chatID,
		).
		First(&run).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrRepositoryRunNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find run: %w", err)
	}
	return &run, nil
}

func (r *GormRepository) LoadRunExecution(
	ctx context.Context,
	runID uuid.UUID,
) (*RunExecution, error) {
	var run Run
	if err := r.db.WithContext(ctx).First(&run, "id = ?", runID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrRepositoryRunNotFound
		}
		return nil, fmt.Errorf("load run: %w", err)
	}

	var outputMessage Message
	if err := r.db.WithContext(ctx).
		First(&outputMessage, "id = ?", run.OutputMessageID).Error; err != nil {
		return nil, fmt.Errorf("load output message: %w", err)
	}

	return &RunExecution{
		Run:           run,
		OutputMessage: outputMessage,
	}, nil
}

// ReserveSubmitEvents allocates thread.updated, message.completed and the
// initial run.status as one consecutive Thread sequence range.
func (r *GormRepository) ReserveSubmitEvents(ctx context.Context, runID uuid.UUID) ([3]int64, error) {
	var sequences [3]int64
	err := r.withLockedRun(ctx, runID, func(tx *gorm.DB, run *Run) error {
		if run.Status != RunStatusPending {
			return ErrRepositoryInvalidRunState
		}
		first, _, err := reserveThreadSeq(tx, run.ChatID, 3)
		if err != nil {
			return err
		}
		sequences = [3]int64{first, first + 1, first + 2}
		return nil
	})
	return sequences, err
}

func (r *GormRepository) NextSeq(
	ctx context.Context,
	runID uuid.UUID,
	allowed []RunStatus,
	now time.Time,
) (int64, error) {
	var seq int64
	err := r.withLockedRun(ctx, runID, func(tx *gorm.DB, run *Run) error {
		if !containsRunStatus(allowed, run.Status) {
			return ErrRepositoryInvalidRunState
		}
		first, _, err := reserveThreadSeq(tx, run.ChatID, 1)
		seq = first
		return err
	})
	return seq, err
}

func (r *GormRepository) TransitionRun(
	ctx context.Context,
	runID uuid.UUID,
	allowed []RunStatus,
	next RunStatus,
	now time.Time,
) (RunStatus, int64, error) {
	var previous RunStatus
	var seq int64

	err := r.withLockedRun(ctx, runID, func(tx *gorm.DB, run *Run) error {
		if !containsRunStatus(allowed, run.Status) {
			return ErrRepositoryInvalidRunState
		}

		previous = run.Status
		first, _, err := reserveThreadSeq(tx, run.ChatID, 1)
		if err != nil {
			return err
		}
		seq = first
		updates := map[string]any{
			"status":     next,
			"updated_at": now,
		}
		if next == RunStatusRunning {
			updates["started_at"] = now
		}
		return tx.Model(run).Updates(updates).Error
	})
	return previous, seq, err
}

func (r *GormRepository) StartMessage(
	ctx context.Context,
	runID uuid.UUID,
	messageID uuid.UUID,
	format TextFormat,
	now time.Time,
) (int64, error) {
	var seq int64
	err := r.withLockedRun(ctx, runID, func(tx *gorm.DB, run *Run) error {
		if !containsRunStatus(
			[]RunStatus{RunStatusRunning},
			run.Status,
		) {
			return ErrRepositoryInvalidRunState
		}
		result := tx.Model(&Message{}).
			Where("id = ? AND run_id = ?", messageID, runID).
			Updates(map[string]any{
				"status":         MessageStatusStreaming,
				"content_format": format,
				"parts":          json.RawMessage(`[]`),
				"updated_at":     now,
			})
		if result.Error != nil {
			return fmt.Errorf("start assistant message: %w", result.Error)
		}
		if result.RowsAffected != 1 {
			return errors.New("assistant message not found")
		}
		first, _, err := reserveThreadSeq(tx, run.ChatID, 1)
		seq = first
		return err
	})
	return seq, err
}

func (r *GormRepository) AppendContent(
	ctx context.Context,
	runID uuid.UUID,
	messageID uuid.UUID,
	delta string,
	parts json.RawMessage,
	eventCount int,
	now time.Time,
) (int64, error) {
	var seq int64

	err := r.withLockedRun(ctx, runID, func(tx *gorm.DB, run *Run) error {
		if !containsRunStatus(
			[]RunStatus{RunStatusRunning},
			run.Status,
		) {
			return ErrRepositoryInvalidRunState
		}

		messageResult := tx.Model(&Message{}).
			Where("id = ? AND run_id = ?", messageID, runID).
			Updates(map[string]any{
				"content":    gorm.Expr("content || ?", delta),
				"parts":      parts,
				"status":     MessageStatusStreaming,
				"updated_at": now,
			})
		if messageResult.Error != nil {
			return fmt.Errorf("append assistant message: %w", messageResult.Error)
		}
		if messageResult.RowsAffected != 1 {
			return errors.New("assistant message not found")
		}

		if eventCount == 0 {
			return nil
		}
		first, _, err := reserveThreadSeq(tx, run.ChatID, int64(eventCount))
		seq = first
		return err
	})
	return seq, err
}

func (r *GormRepository) CompleteRun(
	ctx context.Context,
	runID uuid.UUID,
	messageID uuid.UUID,
	fullText string,
	parts json.RawMessage,
	format TextFormat,
	agentContext json.RawMessage,
	now time.Time,
) (int64, int64, error) {
	var messageSeq int64
	var statusSeq int64

	err := r.withLockedRun(ctx, runID, func(tx *gorm.DB, run *Run) error {
		if !containsRunStatus(
			[]RunStatus{RunStatusPending, RunStatusRunning},
			run.Status,
		) {
			return ErrRepositoryInvalidRunState
		}

		messageResult := tx.Model(&Message{}).
			Where("id = ? AND run_id = ?", messageID, runID).
			Updates(map[string]any{
				"content":        fullText,
				"parts":          parts,
				"agent_context":  agentContext,
				"content_format": format,
				"status":         MessageStatusCompleted,
				"updated_at":     now,
				"completed_at":   now,
			})
		if messageResult.Error != nil {
			return fmt.Errorf("complete assistant message: %w", messageResult.Error)
		}
		if messageResult.RowsAffected != 1 {
			return errors.New("assistant message not found")
		}

		first, last, err := reserveThreadSeq(tx, run.ChatID, 2)
		if err != nil {
			return err
		}
		messageSeq = first
		statusSeq = last
		return tx.Model(run).Updates(map[string]any{
			"status":          RunStatusCompleted,
			"error_code":      nil,
			"error_message":   nil,
			"error_retryable": false,
			"updated_at":      now,
			"completed_at":    now,
		}).Error
	})
	return messageSeq, statusSeq, err
}

func (r *GormRepository) EndRun(
	ctx context.Context,
	runID uuid.UUID,
	messageID uuid.UUID,
	status RunStatus,
	code string,
	message string,
	retryable bool,
	now time.Time,
) (EndRunResult, error) {
	if status != RunStatusFailed && status != RunStatusCancelled {
		return EndRunResult{}, errors.New("end run requires failed or cancelled status")
	}

	var result EndRunResult
	err := r.withLockedRun(ctx, runID, func(tx *gorm.DB, run *Run) error {
		if !containsRunStatus(
			[]RunStatus{RunStatusPending, RunStatusRunning, RunStatusWaitingUser},
			run.Status,
		) {
			return ErrRepositoryInvalidRunState
		}

		var tools []AgentBlock
		if err := tx.Where("run_id = ? AND kind = ? AND status = ?", runID, BlockKindTool, "running").
			Order("sequence ASC, id ASC").Find(&tools).Error; err != nil {
			return fmt.Errorf("load unfinished tools: %w", err)
		}

		var thoughts []AgentBlock
		if err := tx.Where("run_id = ? AND kind = ? AND status = ?", runID, BlockKindThinking, "streaming").Order("sequence ASC, id ASC").Find(&thoughts).Error; err != nil {
			return fmt.Errorf("load unfinished thinking: %w", err)
		}
		result.PreviousStatus = run.Status
		first, last, err := reserveThreadSeq(tx, run.ChatID, int64(len(tools)+len(thoughts))+2)
		if err != nil {
			return err
		}
		for index, block := range thoughts {
			var data thinkingBlockData
			if err := json.Unmarshal(block.Data, &data); err != nil {
				return fmt.Errorf("decode unfinished thinking: %w", err)
			}
			if err := tx.Model(&block).Updates(map[string]any{"status": string(status), "updated_at": now}).Error; err != nil {
				return err
			}
			result.ThinkingTerminals = append(result.ThinkingTerminals, ThinkingTerminal{ID: block.ID, Seq: first + int64(index), Content: data.Content, ContentOffset: data.ContentOffset})
		}
		first += int64(len(thoughts))
		result.MessageSeq = last - 1
		result.StatusSeq = last
		toolError := ProtocolError{Code: code, Message: message}
		if status == RunStatusCancelled {
			toolError = ProtocolError{Code: "RUN_CANCELLED", Message: "工具调用已取消"}
		}
		for index, block := range tools {
			var data toolBlockData
			if err := json.Unmarshal(block.Data, &data); err != nil {
				return fmt.Errorf("decode unfinished tool %s: %w", block.ID, err)
			}
			data.Error = &toolError
			raw, err := json.Marshal(data)
			if err != nil {
				return fmt.Errorf("encode failed tool %s: %w", block.ID, err)
			}
			if err := tx.Model(&block).Updates(map[string]any{
				"status": "failed", "data": json.RawMessage(raw), "updated_at": now,
			}).Error; err != nil {
				return fmt.Errorf("fail unfinished tool %s: %w", block.ID, err)
			}
			result.ToolFailures = append(result.ToolFailures, ToolFailure{
				ToolCallID: block.ID, Seq: first + int64(index), Error: toolError,
			})
		}

		messageStatus := MessageStatusFailed
		if status == RunStatusCancelled {
			messageStatus = MessageStatusCancelled
		}

		messageResult := tx.Model(&Message{}).
			Where("id = ? AND run_id = ?", messageID, runID).
			Updates(map[string]any{
				"status":       messageStatus,
				"updated_at":   now,
				"completed_at": now,
			})
		if messageResult.Error != nil {
			return fmt.Errorf("end assistant message: %w", messageResult.Error)
		}
		if messageResult.RowsAffected != 1 {
			return errors.New("assistant message not found")
		}

		updates := map[string]any{
			"status":          status,
			"updated_at":      now,
			"completed_at":    now,
			"error_code":      nil,
			"error_message":   nil,
			"error_retryable": false,
		}
		if code != "" {
			updates["error_code"] = code
		}
		if message != "" {
			updates["error_message"] = message
		}
		if code != "" {
			updates["error_retryable"] = retryable
		}
		return tx.Model(run).Updates(updates).Error
	})
	if err != nil {
		return EndRunResult{}, err
	}
	return result, nil
}

func (r *GormRepository) SaveThinking(
	ctx context.Context,
	runID uuid.UUID,
	blockID string,
	content string,
	status string,
	contentOffset *int,
	now time.Time,
) (int64, error) {
	data, err := json.Marshal(thinkingBlockData{Content: content, ContentOffset: contentOffset})
	if err != nil {
		return 0, fmt.Errorf("encode thinking block: %w", err)
	}
	return r.saveBlock(ctx, runID, AgentBlock{
		ID: blockID, Kind: BlockKindThinking, Status: status, Data: data,
		CreatedAt: now, UpdatedAt: now,
	})
}

// 问题快照与 waiting_user 在同一个事务中提交，刷新页面时不会只看到一半状态。
func (r *GormRepository) PauseInteraction(ctx context.Context, runID uuid.UUID, id string, questions []HITLQuestion, contentOffset *int, now time.Time) ([2]int64, error) {
	var sequences [2]int64
	raw, err := json.Marshal(interactionBlockData{Questions: questions, ContentOffset: contentOffset})
	if err != nil {
		return sequences, err
	}
	err = r.withLockedRun(ctx, runID, func(tx *gorm.DB, run *Run) error {
		if run.Status != RunStatusRunning {
			return ErrRepositoryInvalidRunState
		}
		first, last, err := reserveThreadSeq(tx, run.ChatID, 2)
		if err != nil {
			return err
		}
		sequences = [2]int64{first, last}
		block := AgentBlock{ID: id, ChatID: run.ChatID, RunID: run.ID, Kind: BlockKindInteraction,
			Status: "requested", Data: raw, Sequence: first, CreatedAt: now, UpdatedAt: now}
		if err := tx.Create(&block).Error; err != nil {
			return err
		}
		return tx.Model(run).Updates(map[string]any{"status": RunStatusWaitingUser, "updated_at": now}).Error
	})
	return sequences, err
}

func (r *GormRepository) ResolveInteraction(ctx context.Context, runID uuid.UUID, id string, answers []HITLAnswer, now time.Time) ([2]int64, error) {
	var sequences [2]int64
	err := r.withLockedRun(ctx, runID, func(tx *gorm.DB, run *Run) error {
		if run.Status != RunStatusWaitingUser {
			return ErrRepositoryInvalidRunState
		}
		var block AgentBlock
		if err := tx.Where("run_id = ? AND id = ? AND kind = ? AND status = ?", runID, id, BlockKindInteraction, "requested").First(&block).Error; err != nil {
			return err
		}
		var data interactionBlockData
		if err := json.Unmarshal(block.Data, &data); err != nil {
			return err
		}
		data.Answers = answers
		raw, err := json.Marshal(data)
		if err != nil {
			return err
		}
		first, last, err := reserveThreadSeq(tx, run.ChatID, 2)
		if err != nil {
			return err
		}
		sequences = [2]int64{first, last}
		if err := tx.Model(&block).Updates(map[string]any{"status": "resolved", "data": json.RawMessage(raw), "updated_at": now}).Error; err != nil {
			return err
		}
		// 恢复不覆盖首次 started_at，也不创建新的输出消息。
		return tx.Model(run).Updates(map[string]any{"status": RunStatusRunning, "updated_at": now}).Error
	})
	return sequences, err
}

func (r *GormRepository) SaveTool(
	ctx context.Context,
	runID uuid.UUID,
	blockID string,
	status string,
	data toolBlockData,
	now time.Time,
) (int64, error) {
	raw, err := json.Marshal(data)
	if err != nil {
		return 0, fmt.Errorf("encode tool block: %w", err)
	}
	return r.saveBlock(ctx, runID, AgentBlock{
		ID: blockID, Kind: BlockKindTool, Status: status, Data: raw,
		CreatedAt: now, UpdatedAt: now,
	})
}

func (r *GormRepository) saveBlock(
	ctx context.Context,
	runID uuid.UUID,
	block AgentBlock,
) (int64, error) {
	var seq int64
	err := r.withLockedRun(ctx, runID, func(tx *gorm.DB, run *Run) error {
		if run.Status != RunStatusRunning {
			return ErrRepositoryInvalidRunState
		}
		first, _, err := reserveThreadSeq(tx, run.ChatID, 1)
		if err != nil {
			return err
		}
		seq = first
		block.ChatID = run.ChatID
		block.RunID = run.ID
		block.Sequence = seq
		return tx.Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "run_id"}, {Name: "id"}},
			DoUpdates: clause.Assignments(map[string]any{
				"status": block.Status, "data": block.Data, "updated_at": block.UpdatedAt,
			}),
		}).Create(&block).Error
	})
	return seq, err
}

func reserveThreadSeq(tx *gorm.DB, chatID uuid.UUID, count int64) (int64, int64, error) {
	if count <= 0 {
		return 0, 0, errors.New("sequence reservation count must be positive")
	}
	var chat Chat
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&chat, "id = ?", chatID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, 0, ErrRepositoryChatNotFound
	}
	if err != nil {
		return 0, 0, fmt.Errorf("lock thread sequence: %w", err)
	}
	first := chat.LastSeq + 1
	last := chat.LastSeq + count
	// Cursor updates must not change metadata without a thread.updated event.
	if err := tx.Model(&chat).UpdateColumn("last_seq", last).Error; err != nil {
		return 0, 0, fmt.Errorf("advance thread sequence: %w", err)
	}
	return first, last, nil
}

func (r *GormRepository) withLockedRun(
	ctx context.Context,
	runID uuid.UUID,
	fn func(tx *gorm.DB, run *Run) error,
) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var run Run
		err := tx.
			Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&run, "id = ?", runID).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrRepositoryRunNotFound
		}
		if err != nil {
			return fmt.Errorf("lock run: %w", err)
		}
		if err := fn(tx, &run); err != nil {
			return err
		}
		return nil
	})
}

func containsRunStatus(
	statuses []RunStatus,
	target RunStatus,
) bool {
	for _, status := range statuses {
		if status == target {
			return true
		}
	}
	return false
}
