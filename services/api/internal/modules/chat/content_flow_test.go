package chat

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Infinitefft/Eterion/services/api/internal/generativeui"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const contentFixturePartial = "before\n:::ui\n" +
	`{"id":"study","initialState":{"read":false}}` + "\n" +
	`{"id":"root","parentId":null,"type":"card","label":"Study"}` + "\n" +
	`{"id":"read","parentId":"root","type":"checkbox","label":"Read","bind":"read"}` + "\n"

const contentFixtureEnd = ":::endui\nmiddle\n:::ui\n" +
	`{"id":"picture","initialState":{}}` + "\n" +
	`{"id":"image","parentId":null,"type":"image","label":"Image","url":"/image.svg","alt":"Example"}` + "\n:::endui"

func (h *integrationChat) serveContentFixture(r *http.Request, input integrationAgentRequest, question string, emit func(string, any)) {
	if question == "ui-corrected" || question == "ui-tail" {
		delta, final := "draft", contentFixturePartial+contentFixtureEnd
		if question == "ui-tail" {
			delta, final = ":", ":"
		}
		emit("content.delta", map[string]any{"delta": delta})
		emit("content.completed", map[string]any{"content": final, "format": "markdown", "status": "completed"})
		emit("run.completed", map[string]any{"agentContext": []any{}})
		return
	}
	// Boundaries force a buffered UI marker through a zero-content-event batch.
	emit("content.delta", map[string]any{"delta": "before\n:::u"})
	emit("thinking.delta", map[string]any{"delta": "thought"})
	emit("thinking.completed", map[string]any{"content": "thought"})
	emit("content.delta", map[string]any{"delta": "i"})
	emit("tool.started", map[string]any{"toolCallId": "content-tool", "name": "web_search", "args": map[string]any{}})
	emit("tool.completed", map[string]any{"toolCallId": "content-tool"})
	emit("content.delta", map[string]any{"delta": strings.TrimPrefix(contentFixturePartial, "before\n:::ui")})
	if question == "ui-cancel" {
		<-r.Context().Done()
		h.cancelled <- input.RunID
		return
	}
	if question == "ui-detached" {
		select {
		case <-h.contentGate:
		case <-r.Context().Done():
			return
		}
	}
	if question == "ui-upstream-close" {
		return
	}
	if question == "ui-fail" {
		emit("run.failed", map[string]any{"error": map[string]any{"code": "FIXTURE_FAILED", "message": "safe failure", "retryable": true}})
		return
	}
	if question == "ui-unclosed" {
		emit("content.completed", map[string]any{"content": contentFixturePartial, "format": "markdown", "status": "completed"})
		emit("run.completed", map[string]any{})
		return
	}
	extra := ""
	if question == "ui-warning" {
		extra = "not-json\n"
	}
	if question == "ui-oversized" {
		extra = strings.Repeat("x", 64*1024+1)
	}
	if extra != "" {
		emit("content.delta", map[string]any{"delta": extra})
	}
	if question == "ui-oversized" {
		return
	}
	emit("content.delta", map[string]any{"delta": contentFixtureEnd})
	emit("content.completed", map[string]any{"content": contentFixturePartial + extra + contentFixtureEnd, "format": "markdown", "status": "completed"})
	emit("run.completed", map[string]any{})
}

func TestPostgresIMStructuredContent(t *testing.T) {
	for _, question := range []string{"ui-completed", "ui-warning", "ui-corrected", "ui-tail"} {
		t.Run(question, func(t *testing.T) {
			h := newIntegrationChat(t)
			ack := h.submit(CommandThreadStart, uuid.NewString(), question)
			raw := contentFixturePartial + contentFixtureEnd
			if question == "ui-warning" {
				raw = contentFixturePartial + "not-json\n" + contentFixtureEnd
			}
			if question == "ui-tail" {
				raw = ":"
			}
			snapshot := h.checkTerminal(ack, RunStatusCompleted, raw, "")
			var parts []generativeui.Part
			for _, message := range snapshot.Messages {
				if message.ID == ack.OutputMessageID {
					if err := json.Unmarshal(message.Parts, &parts); err != nil {
						t.Fatal(err)
					}
				}
			}
			if question == "ui-tail" {
				if len(parts) != 1 || parts[0].Text != ":" {
					t.Fatal("Finish lost buffered plain text")
				}
			} else if len(parts) != 4 || parts[1].Block.InitialState["read"] != false || len(parts[1].Block.Tree.Children) != 1 || parts[3].Block.Tree.ID != "image" {
				t.Fatalf("unexpected structured parts: %#v", parts)
			}
			warnings, nodes, ends := 0, 0, 0
			for _, frame := range h.frames {
				if frame.Type == string(EventMessageStarted) {
					assertPartsJSON(t, decodeIntegrationPayload[MessageStartedPayload](t, frame).Parts, json.RawMessage(`[]`))
				}
				if frame.Type == "message.delta" {
					t.Fatal("legacy content delta still published")
				}
				if frame.Type != string(EventMessageContent) {
					continue
				}
				event := decodeIntegrationPayload[generativeui.ContentEvent](t, frame)
				switch event.Type {
				case "warning":
					warnings++
				case "ui.node":
					nodes++
				case "ui.end":
					ends++
				}
			}
			if question == "ui-corrected" && nodes != 0 {
				t.Fatal("authoritative completion replayed nodes")
			}
			if question == "ui-completed" && (nodes != 3 || ends != 2 || len(snapshot.Blocks) != 2) {
				t.Fatal("content events or process blocks missing")
			}
			wantWarnings := 0
			if question == "ui-warning" {
				wantWarnings = 1
			}
			if warnings != wantWarnings {
				t.Fatal("warning semantics changed")
			}
		})
	}
}

func TestPostgresIMStructuredFailureAndCancel(t *testing.T) {
	for _, sample := range []struct {
		question string
		status   RunStatus
		code     string
	}{
		{"ui-fail", RunStatusFailed, "FIXTURE_FAILED"},
		{"ui-unclosed", RunStatusFailed, "AGENT_RUN_FAILED"},
		{"ui-oversized", RunStatusFailed, "AGENT_RUN_FAILED"},
		{"ui-upstream-close", RunStatusFailed, "AGENT_PROTOCOL_ERROR"},
		{"ui-cancel", RunStatusCancelled, ""},
	} {
		t.Run(sample.question, func(t *testing.T) {
			h := newIntegrationChat(t)
			ack := h.submit(CommandThreadStart, uuid.NewString(), sample.question)
			if sample.status == RunStatusCancelled {
				h.readUntil(func(frame integrationFrame) bool {
					return frame.Type == string(EventMessageContent) && decodeIntegrationPayload[generativeui.ContentEvent](t, frame).Type == "ui.node"
				})
				h.command(ClientCommand{Type: CommandRunCancel, RequestID: uuid.NewString(), ThreadID: ack.ThreadID, RunID: ack.RunID})
			}
			raw := contentFixturePartial
			if sample.question == "ui-oversized" {
				raw += strings.Repeat("x", 64*1024+1)
			}
			snapshot := h.checkTerminal(ack, sample.status, raw, sample.code)
			for _, message := range snapshot.Messages {
				if message.ID != ack.OutputMessageID {
					continue
				}
				var parts []generativeui.Part
				if err := json.Unmarshal(message.Parts, &parts); err != nil {
					t.Fatal(err)
				}
				if len(parts) != 2 || parts[1].Block.Tree.ID != "root" || parts[1].Block.InitialState["read"] != false {
					t.Fatal("partial UI was lost or reset")
				}
			}
		})
	}
}

func TestPostgresIMContentWriteFailureDoesNotPublish(t *testing.T) {
	h := newIntegrationChat(t)
	const callback = "test:reject_content_write"
	if err := h.db.Callback().Update().After("gorm:update").Register(callback, func(tx *gorm.DB) {
		updates, ok := tx.Statement.Dest.(map[string]any)
		if tx.Statement.Table == "messages" && ok {
			if _, exists := updates["content"]; exists {
				tx.AddError(errors.New("fixture content write failed"))
			}
		}
	}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { h.db.Callback().Update().Remove(callback) })
	ack := h.submit(CommandThreadStart, uuid.NewString(), "ui-completed")
	snapshot := h.checkTerminal(ack, RunStatusFailed, "", "AGENT_RUN_FAILED")
	for _, frame := range h.frames {
		if frame.Type == string(EventMessageContent) {
			t.Fatal("uncommitted content was published")
		}
	}
	for _, message := range snapshot.Messages {
		if message.ID == ack.OutputMessageID {
			assertPartsJSON(t, message.Parts, json.RawMessage(`[]`))
		}
	}
}

func TestPostgresIMDisconnectRecoversStructuredSnapshot(t *testing.T) {
	h := newIntegrationChat(t)
	ack := h.submit(CommandThreadStart, uuid.NewString(), "ui-detached")
	h.readUntil(func(frame integrationFrame) bool {
		return frame.Type == string(EventMessageContent) && decodeIntegrationPayload[generativeui.ContentEvent](t, frame).Type == "ui.node"
	})
	if err := h.socket.Close(); err != nil {
		t.Fatal(err)
	}
	h.socket = nil
	close(h.contentGate)
	deadline := time.Now().Add(5 * time.Second)
	for {
		response, err := h.server.Client().Get(h.server.URL + "/api/chat/" + ack.ThreadID + "/snapshot")
		if err != nil {
			t.Fatal(err)
		}
		var envelope struct {
			Data integrationSnapshot `json:"data"`
		}
		err = json.NewDecoder(response.Body).Decode(&envelope)
		response.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		for _, run := range envelope.Data.Runs {
			if run.ID != ack.RunID || run.Status != RunStatusCompleted {
				continue
			}
			for _, message := range envelope.Data.Messages {
				if message.ID == ack.OutputMessageID {
					var parts []generativeui.Part
					if err := json.Unmarshal(message.Parts, &parts); err != nil {
						t.Fatal(err)
					}
					if len(parts) != 4 || parts[3].Block.Tree.ID != "image" || message.Content != contentFixturePartial+contentFixtureEnd {
						t.Fatal("snapshot did not restore completed content")
					}
					var chat Chat
					if err := h.db.First(&chat, "id = ?", ack.ThreadID).Error; err != nil {
						t.Fatal(err)
					}
					if envelope.Data.LastSeqID != chat.LastSeq {
						t.Fatal("snapshot cursor differs from committed state")
					}
					return
				}
			}
		}
		if time.Now().After(deadline) {
			t.Fatal("Run did not finish after browser disconnected")
		}
		time.Sleep(20 * time.Millisecond)
	}
}
