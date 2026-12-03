package chat

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func TestPostgresContentAndSequenceCommitTogether(t *testing.T) {
	db, userID := newIntegrationDatabase(t)
	repository := NewRepository(db)
	ctx := context.Background()
	now := time.Now().UTC()
	messageID := uuid.New()
	record, err := repository.StartChat(ctx, userID, uuid.New(), messageID, messageID.String(), "test-model", "Content", "question", TextFormatPlainText, now)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := repository.TransitionRun(ctx, record.Run.ID, []RunStatus{RunStatusPending}, RunStatusRunning, now); err != nil {
		t.Fatal(err)
	}
	startedSeq, err := repository.StartMessage(ctx, record.Run.ID, record.Run.OutputMessageID, TextFormatMarkdown, now)
	if err != nil {
		t.Fatal(err)
	}
	first, err := repository.AppendContent(ctx, record.Run.ID, record.Run.OutputMessageID, ":::u", json.RawMessage(`[]`), 0, now)
	if err != nil || first != 0 {
		t.Fatalf("zero-event append: seq=%d err=%v", first, err)
	}
	execution, err := repository.LoadRunExecution(ctx, record.Run.ID)
	if err != nil {
		t.Fatal(err)
	}
	assertPartsJSON(t, execution.OutputMessage.Parts, json.RawMessage(`[]`))
	chat, err := repository.FindChatOwned(ctx, userID, record.Chat.ID)
	if err != nil {
		t.Fatal(err)
	}
	if chat.LastSeq != startedSeq || execution.OutputMessage.Content != ":::u" {
		t.Fatal("buffered raw text consumed a sequence or was lost")
	}
	parts := json.RawMessage(`[{"type":"ui","id":"card","block":{"id":"card","initialState":{},"tree":null}}]`)
	first, err = repository.AppendContent(ctx, record.Run.ID, record.Run.OutputMessageID, "i\n", parts, 3, now)
	if err != nil || first != startedSeq+1 {
		t.Fatalf("multi-event append: seq=%d err=%v", first, err)
	}
	chat, err = repository.FindChatOwned(ctx, userID, record.Chat.ID)
	if err != nil {
		t.Fatal(err)
	}
	if chat.LastSeq != startedSeq+3 {
		t.Fatal("event range was not reserved together")
	}

	type failSequenceKey struct{}
	const callback = "test:reject_content_sequence"
	if err := db.Callback().Update().After("gorm:update").Register(callback, func(tx *gorm.DB) {
		if tx.Statement.Table == "chats" && tx.Statement.Context.Value(failSequenceKey{}) == true {
			tx.AddError(errors.New("fixture sequence failure"))
		}
	}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Callback().Update().Remove(callback) })
	if _, err := repository.AppendContent(context.WithValue(ctx, failSequenceKey{}, true), record.Run.ID, record.Run.OutputMessageID, "uncommitted", json.RawMessage(`[]`), 2, now); err == nil {
		t.Fatal("sequence failure did not reject transaction")
	}
	execution, err = repository.LoadRunExecution(ctx, record.Run.ID)
	if err != nil {
		t.Fatal(err)
	}
	chat, err = repository.FindChatOwned(ctx, userID, record.Chat.ID)
	if err != nil {
		t.Fatal(err)
	}
	if execution.OutputMessage.Content != ":::ui\n" || chat.LastSeq != startedSeq+3 {
		t.Fatal("failed transaction leaked content or sequence")
	}
	assertPartsJSON(t, execution.OutputMessage.Parts, parts)

	finalParts := json.RawMessage(`[{"type":"text","text":"final"}]`)
	if _, _, err := repository.CompleteRun(ctx, record.Run.ID, record.Run.OutputMessageID, "final", finalParts, TextFormatMarkdown, json.RawMessage(`invalid-json`), now); err == nil {
		t.Fatal("invalid context must roll back final message and Run")
	}
	execution, err = repository.LoadRunExecution(ctx, record.Run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if execution.Run.Status != RunStatusRunning || execution.OutputMessage.Content != ":::ui\n" {
		t.Fatal("failed completion leaked state")
	}
	assertPartsJSON(t, execution.OutputMessage.Parts, parts)
	messageSeq, statusSeq, err := repository.CompleteRun(ctx, record.Run.ID, record.Run.OutputMessageID, "final", finalParts, TextFormatMarkdown, json.RawMessage(`[]`), now)
	if err != nil {
		t.Fatal(err)
	}
	if messageSeq != startedSeq+4 || statusSeq != messageSeq+1 {
		t.Fatal("terminal sequences were not atomic")
	}
	execution, err = repository.LoadRunExecution(ctx, record.Run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if execution.Run.Status != RunStatusCompleted || execution.OutputMessage.Content != "final" {
		t.Fatal("final content or Run not committed")
	}
	assertPartsJSON(t, execution.OutputMessage.Parts, finalParts)
	assertPartsJSON(t, execution.OutputMessage.AgentContext, json.RawMessage(`[]`))
}
