package chat

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestPostgresMessagePartsStorage(t *testing.T) {
	db, userID := newIntegrationDatabase(t)
	repository := NewRepository(db)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	now := time.Now().UTC()
	messageID := uuid.New()
	record, err := repository.StartChat(ctx, userID, uuid.New(), messageID,
		messageID.String(), "test-model", "Parts", "legacy question", TextFormatPlainText, now)
	if err != nil {
		t.Fatal(err)
	}
	var legacy Message
	if err := db.WithContext(ctx).First(&legacy, "id = ?", messageID).Error; err != nil {
		t.Fatal(err)
	}
	if legacy.Parts != nil || legacy.Content != "legacy question" {
		t.Fatal("legacy message must retain its content and SQL NULL parts")
	}

	parts := json.RawMessage(`[{"type":"text","text":"before"},{"type":"ui","id":"study","block":{"id":"study","initialState":{"read":false},"tree":{"id":"root","type":"card","label":"Study","children":[]}}}]`)
	if err := db.WithContext(ctx).Model(&Message{}).Where("id = ?", record.Run.OutputMessageID).
		Updates(map[string]any{"content": "raw model output", "parts": parts}).Error; err != nil {
		t.Fatal(err)
	}
	execution, err := repository.LoadRunExecution(ctx, record.Run.ID)
	if err != nil {
		t.Fatal(err)
	}
	assertPartsJSON(t, execution.OutputMessage.Parts, parts)
	if execution.OutputMessage.Content != "raw model output" {
		t.Fatal("content was not saved alongside parts")
	}
	_, messages, _, _, err := repository.Snapshot(ctx, userID, record.Chat.ID)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, message := range messages {
		if message.ID == record.Run.OutputMessageID {
			assertPartsJSON(t, message.Parts, parts)
			found = true
			// DTO changes belong to the later WS/snapshot integration step.
			encoded, err := json.Marshal(snapshotMessage(message, nil))
			if err != nil {
				t.Fatal(err)
			}
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(encoded, &fields); err != nil {
				t.Fatal(err)
			}
			if _, exists := fields["parts"]; exists {
				t.Fatal("public snapshot contract changed prematurely")
			}
		}
	}
	if !found {
		t.Fatal("snapshot lost assistant message")
	}

	if err := db.WithContext(ctx).Model(&Message{}).Where("id = ?", record.Run.OutputMessageID).
		Update("parts", json.RawMessage(`[]`)).Error; err != nil {
		t.Fatal(err)
	}
	for _, invalid := range []string{`null`, `{}`, `"text"`, `1`, `false`} {
		if err := db.WithContext(ctx).Exec("UPDATE messages SET parts = ?::jsonb WHERE id = ?", invalid, record.Run.OutputMessageID).Error; err == nil {
			t.Fatalf("database accepted non-array parts: %s", invalid)
		}
	}
	execution, err = repository.LoadRunExecution(ctx, record.Run.ID)
	if err != nil {
		t.Fatal(err)
	}
	assertPartsJSON(t, execution.OutputMessage.Parts, json.RawMessage(`[]`))
	if err := db.WithContext(ctx).Model(&Message{}).Where("id = ?", record.Run.OutputMessageID).
		Update("parts", nil).Error; err != nil {
		t.Fatal(err)
	}
	execution, err = repository.LoadRunExecution(ctx, record.Run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if execution.OutputMessage.Parts != nil {
		t.Fatal("SQL NULL parts was not preserved")
	}

	// Run Down and Up only in the helper's isolated schema.
	_, currentFile, _, _ := runtime.Caller(0)
	migrationPath := filepath.Join(filepath.Dir(currentFile), "..", "..", "..", "migrations", "00012_add_message_parts.sql")
	migration, err := os.ReadFile(migrationPath)
	if err != nil {
		t.Fatal(err)
	}
	_, up, ok := strings.Cut(string(migration), "-- +goose Up")
	if !ok {
		t.Fatal("missing Up migration")
	}
	up, down, ok := strings.Cut(up, "-- +goose Down")
	if !ok {
		t.Fatal("missing Down migration")
	}
	if err := db.WithContext(ctx).Exec(down).Error; err != nil {
		t.Fatal(err)
	}
	var content string
	if err := db.WithContext(ctx).Raw("SELECT content FROM messages WHERE id = ?", messageID).Scan(&content).Error; err != nil {
		t.Fatal(err)
	}
	if content != "legacy question" {
		t.Fatal("Down migration changed legacy content")
	}
	if err := db.WithContext(ctx).Exec(up).Error; err != nil {
		t.Fatal(err)
	}
	execution, err = repository.LoadRunExecution(ctx, record.Run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if execution.OutputMessage.Parts != nil {
		t.Fatal("reapplied migration must default to SQL NULL")
	}
}

func assertPartsJSON(t *testing.T, actual, expected json.RawMessage) {
	t.Helper()
	var actualValue, expectedValue any
	if err := json.Unmarshal(actual, &actualValue); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(expected, &expectedValue); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(actualValue, expectedValue) {
		t.Fatalf("parts changed: got %s, want %s", actual, expected)
	}
}
