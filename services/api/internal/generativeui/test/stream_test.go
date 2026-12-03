package generativeui_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/Infinitefft/Eterion/services/api/internal/generativeui"
)

const streamHeader = `{"id":"study","initialState":{"read":false}}`
const streamRoot = `{"id":"root","parentId":null,"type":"card","label":"学习"}`
const streamCheckbox = `{"id":"read","parentId":"root","type":"checkbox","label":"阅读","bind":"read"}`

func streamBlock(header string, nodes ...string) string {
	return ":::ui\n" + header + "\n" + strings.Join(nodes, "\n") + "\n:::endui\n"
}

func readContentStream(t *testing.T, input string, step int) (*generativeui.ContentStream, []generativeui.ContentEvent) {
	t.Helper()
	stream := generativeui.NewContentStream()
	var events []generativeui.ContentEvent
	if step <= 0 {
		step = len(input) + 1
	}
	for offset := 0; offset < len(input); offset += step {
		batch, err := stream.Push(input[offset:min(offset+step, len(input))])
		events = append(events, batch...)
		if err != nil {
			t.Fatal(err)
		}
	}
	batch, err := stream.Finish()
	if err != nil {
		t.Fatal(err)
	}
	return stream, append(events, batch...)
}

func contentParts(t *testing.T, stream *generativeui.ContentStream) []generativeui.Part {
	t.Helper()
	encoded, err := stream.PartsJSON()
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(encoded, []byte(`"parentId"`)) {
		t.Fatalf("tree contains transport parentId: %s", encoded)
	}
	var parts []generativeui.Part
	if err := json.Unmarshal(encoded, &parts); err != nil {
		t.Fatal(err)
	}
	return parts
}

func normalizeContentEvents(events []generativeui.ContentEvent) []generativeui.ContentEvent {
	var normalized []generativeui.ContentEvent
	for _, event := range events {
		last := len(normalized) - 1
		if event.Type == "text.delta" && last >= 0 && normalized[last].Type == "text.delta" {
			normalized[last].Text += event.Text
		} else {
			normalized = append(normalized, event)
		}
	}
	return normalized
}

func TestContentStreamMixedAndChunked(t *testing.T) {
	nested := `{"id":"nested","parentId":"root","type":"card","label":"Nested"}`
	sibling := `{"id":"last","parentId":"root","type":"card","label":"Last"}`
	child := strings.Replace(streamCheckbox, `"parentId":"root"`, `"parentId":"nested"`, 1)
	image := `{"id":"image","parentId":null,"type":"image","label":"Image","url":"/image.svg","alt":"Example"}`
	input := "before 中文\n" + streamBlock(streamHeader, streamRoot, nested, child, sibling) + "middle\n" +
		streamBlock(`{"id":"picture","initialState":{}}`, image) + "after"
	for _, input := range []string{input, strings.ReplaceAll(input, "\n", "\r\n")} {
		whole, wholeEvents := readContentStream(t, input, 0)
		wholeParts := contentParts(t, whole)
		if len(wholeParts) != 5 || wholeParts[1].Type != "ui" || wholeParts[3].ID != "picture" {
			t.Fatalf("unexpected mixed parts: %#v", wholeParts)
		}
		block := wholeParts[1].Block
		if block.InitialState["read"] != false || block.Tree.Children[0].ID != "nested" || block.Tree.Children[0].Children[0].ID != "read" {
			t.Fatal("nested tree or initial state changed")
		}
		if len(block.Tree.Children) != 2 || block.Tree.Children[1].ID != "last" || block.Tree.Children[1].Children == nil {
			t.Fatal("sibling order or empty card children changed")
		}
		if wholeParts[3].Block.Tree.Children != nil {
			t.Fatal("leaf must not have children")
		}
		for _, step := range []int{1, 2, 7, 31} {
			chunked, events := readContentStream(t, input, step)
			if !reflect.DeepEqual(contentParts(t, chunked), wholeParts) {
				t.Fatalf("parts differ with chunk size %d", step)
			}
			if !reflect.DeepEqual(normalizeContentEvents(events), normalizeContentEvents(wholeEvents)) {
				t.Fatalf("event order or payload differs with chunk size %d", step)
			}
		}
	}
}

func TestContentStreamEventWireShape(t *testing.T) {
	_, events := readContentStream(t, "before\n"+streamBlock(streamHeader, streamRoot, streamCheckbox)+"after", 0)
	want := []string{"text.delta", "ui.start", "ui.node", "ui.node", "ui.end", "text.delta"}
	if len(events) != len(want) {
		t.Fatalf("unexpected event count: %d", len(events))
	}
	for index, event := range events {
		if event.Type != want[index] {
			t.Fatalf("event %d: got %s, want %s", index, event.Type, want[index])
		}
		encoded, err := json.Marshal(event)
		if err != nil {
			t.Fatal(err)
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(encoded, &fields); err != nil {
			t.Fatal(err)
		}
		if _, exists := fields["kind"]; exists {
			t.Fatal("event discriminator must be type")
		}
		if event.Type == "ui.start" {
			var block map[string]json.RawMessage
			if err := json.Unmarshal(fields["block"], &block); err != nil {
				t.Fatal(err)
			}
			if len(block) != 2 || block["id"] == nil || block["initialState"] == nil {
				t.Fatalf("ui.start must only carry block header: %s", encoded)
			}
		}
		if event.Type == "ui.node" && !bytes.Contains(encoded, []byte(`"parentId"`)) {
			t.Fatal("node event lost parentId")
		}
	}
}

func TestContentStreamInvalidUIRecovery(t *testing.T) {
	for _, sample := range []struct {
		name    string
		header  string
		nodes   []string
		count   int
		blockID string
	}{
		{"invalid-header-json", "not-json", []string{streamRoot}, 0, ""},
		{"invalid-state", `{"id":"study","initialState":{"bad":[]}}`, []string{streamRoot}, 0, ""},
		{"invalid-node-json", streamHeader, []string{streamRoot, "not-json", streamCheckbox}, 1, "study"},
		{"unknown-node", streamHeader, []string{streamRoot, `{"id":"x","parentId":"root","type":"unknown","label":"X"}`, streamCheckbox}, 1, "study"},
		{"parent-order", streamHeader, []string{streamRoot, strings.Replace(streamCheckbox, `"parentId":"root"`, `"parentId":"future"`, 1), streamCheckbox}, 1, "study"},
		{"wrong-binding", streamHeader, []string{streamRoot, strings.Replace(streamCheckbox, `"bind":"read"`, `"bind":"missing"`, 1), streamCheckbox}, 1, "study"},
		{"duplicate-node", streamHeader, []string{streamRoot, streamRoot, streamCheckbox}, 1, "study"},
		{"second-root", streamHeader, []string{streamRoot, strings.Replace(streamCheckbox, `"parentId":"root"`, `"parentId":null`, 1), streamCheckbox}, 1, "study"},
		{"leaf-parent", streamHeader, []string{strings.Replace(streamCheckbox, `"parentId":"root"`, `"parentId":null`, 1), `{"id":"child","parentId":"read","type":"card","label":"Child"}`}, 1, "study"},
		{"header-without-root", streamHeader, nil, 0, "study"},
	} {
		t.Run(sample.name, func(t *testing.T) {
			input := "before\n" + streamBlock(sample.header, sample.nodes...) + "between\n" + streamBlock(`{"id":"next","initialState":{}}`, streamRoot) + "after"
			stream, events := readContentStream(t, input, 1)
			warnings, ends, nodes := 0, 0, 0
			for _, event := range events {
				if event.Type == "warning" {
					warnings++
					if event.Code != "invalid_ui" || event.Message == "" || event.BlockID != sample.blockID {
						t.Fatalf("unexpected warning: %#v", event)
					}
				}
				if event.Type == "ui.end" && event.BlockID == "study" {
					ends++
				}
				if event.Type == "ui.node" && event.BlockID == "study" {
					nodes++
				}
			}
			if warnings != 1 || nodes != sample.count || (ends == 1) != (sample.blockID != "") {
				t.Fatalf("warning/end/node counts: %d/%d/%d", warnings, ends, nodes)
			}
			parts := contentParts(t, stream)
			if parts[len(parts)-2].ID != "next" || parts[len(parts)-1].Text != "after" {
				t.Fatal("failed to recover after invalid block")
			}
			if sample.blockID == "study" && sample.count == 0 && parts[1].Block.Tree != nil {
				t.Fatal("empty block must preserve null tree")
			}
		})
	}

	t.Run("empty-block", func(t *testing.T) {
		stream, events := readContentStream(t, ":::ui\n:::endui\nafter", 1)
		events = normalizeContentEvents(events)
		if len(events) != 2 || events[0].Type != "warning" || events[1].Text != "after" {
			t.Fatalf("unexpected empty-block output: %#v", events)
		}
		if parts := contentParts(t, stream); len(parts) != 1 || parts[0].Text != "after" {
			t.Fatal("invalid empty block created a UI part")
		}
	})
	t.Run("duplicate-block", func(t *testing.T) {
		stream, events := readContentStream(t, streamBlock(streamHeader, streamRoot)+streamBlock(streamHeader, streamRoot), 0)
		parts := contentParts(t, stream)
		if len(parts) != 1 || len(events) != 4 || events[3].Type != "warning" || events[3].BlockID != "" {
			t.Fatal("duplicate block must not replace or recreate accepted block")
		}
	})
}

func TestContentStreamFinishAndSnapshots(t *testing.T) {
	stream := generativeui.NewContentStream()
	initial, err := stream.PartsJSON()
	if err != nil || string(initial) != "[]" {
		t.Fatalf("initial parts: %s, %v", initial, err)
	}
	start, err := stream.Push(":::ui\n" + streamHeader + "\n" + streamRoot + "\n")
	if err != nil || len(start) != 2 {
		t.Fatalf("starting block: %v", err)
	}
	snapshot, err := stream.PartsJSON()
	if err != nil {
		t.Fatal(err)
	}
	saved := append([]byte(nil), snapshot...)
	if events, err := stream.Push(streamCheckbox + "\n:::endui"); err != nil || len(events) != 1 {
		t.Fatalf("node before final marker flush: %v", err)
	}
	end, err := stream.Finish()
	if err != nil || len(end) != 1 || end[0].Type != "ui.end" {
		t.Fatalf("end marker without newline: %#v, %v", end, err)
	}
	if !bytes.Equal(snapshot, saved) || start[0].Block.InitialState["read"] != false {
		t.Fatal("later input modified earlier snapshot or initial state")
	}
	snapshot[0] = '!'
	if parts := contentParts(t, stream); len(parts[0].Block.Tree.Children) != 1 || parts[0].Block.InitialState["read"] != false {
		t.Fatal("snapshot bytes mutated stream or initial state")
	}
	if events, err := stream.Finish(); err != nil || len(events) != 0 {
		t.Fatal("repeated finish emitted events or failed")
	}
	if events, err := stream.Push("later"); err == nil || len(events) != 0 {
		t.Fatal("accepted input after finish")
	}
	plain, events := readContentStream(t, "plain\n:::u", 1)
	if parts := contentParts(t, plain); len(parts) != 1 || parts[0].Text != "plain\n:::u" || events[len(events)-1].Text != ":::u" {
		t.Fatal("finish lost pending ordinary text")
	}
}

func TestContentStreamFatalErrorsPreserveAcceptedOutput(t *testing.T) {
	for _, oversized := range []bool{false, true} {
		stream := generativeui.NewContentStream()
		input := "before\n:::ui\n" + streamHeader + "\n" + streamRoot + "\n"
		if oversized {
			input += strings.Repeat("x", 64*1024+1)
		}
		events, pushErr := stream.Push(input)
		if len(events) != 3 {
			t.Fatalf("lost accepted events: %#v", events)
		}
		var failure error
		if oversized {
			failure = pushErr
			if failure == nil || !strings.Contains(failure.Error(), "size limit") {
				t.Fatalf("expected size error, got %v", failure)
			}
		} else {
			if pushErr != nil {
				t.Fatal(pushErr)
			}
			ended, err := stream.Finish()
			failure = err
			if failure == nil || !strings.Contains(failure.Error(), "missing :::endui") || len(ended) != 0 {
				t.Fatalf("expected unclosed error without success event: %v", failure)
			}
		}
		before, err := stream.PartsJSON()
		if err != nil {
			t.Fatal(err)
		}
		if events, err := stream.Push("ignored"); !errors.Is(err, failure) || len(events) != 0 {
			t.Fatal("fatal error did not stop later input")
		}
		if events, err := stream.Finish(); !errors.Is(err, failure) || len(events) != 0 {
			t.Fatal("finish did not preserve fatal error")
		}
		after, err := stream.PartsJSON()
		if err != nil || !bytes.Equal(before, after) {
			t.Fatal("failed stream changed accepted parts")
		}
		parts := contentParts(t, stream)
		if len(parts) != 2 || parts[0].Text != "before\n" || parts[1].Block.Tree.ID != "root" {
			t.Fatal("partial content was discarded")
		}
	}
}
