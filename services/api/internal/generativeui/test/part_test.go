package generativeui_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/Infinitefft/Eterion/services/api/internal/generativeui"
)

func TestPartsJSONRoundtrip(t *testing.T) {
	names := []string{"empty-parts", "empty-text", "pending-ui", "mixed-all-components"}
	for index, input := range []string{
		`[]`,
		`[{"type":"text","text":""}]`,
		`[{"type":"ui","id":"pending","block":{"id":"pending","initialState":{},"tree":null}}]`,
		`[
		  {"type":"text","text":"正文"},
		  {"type":"ui","id":"sample","block":{"id":"sample","initialState":{"done":false,"price":0,"name":"","level":""},"tree":
		    {"id":"root","type":"card","label":"Root","children":[
		      {"id":"nested","type":"card","label":"Nested","children":[]},
		      {"id":"check","type":"checkbox","label":"Task","bind":"done"},
		      {"id":"progress","type":"progress","label":"Progress","max":1,"valueFrom":{"fn":"countChecked","args":["done"]}},
		      {"id":"slider","type":"slider","label":"Price","bind":"price","min":0,"max":100,"step":1},
		      {"id":"number","type":"number","label":"Total","valueFrom":{"type":"variable","key":"price"}},
		      {"id":"input","type":"input","label":"Name","bind":"name","required":true,"minLength":0},
		      {"id":"select","type":"select","label":"Level","bind":"level","options":[{"label":"Beginner","value":"beginner"}]},
		      {"id":"submit","type":"button","label":"Submit","keys":["name"],"promptTemplate":"Plan for {{name}}"},
		      {"id":"image","type":"image","label":"Image","url":"/image.svg","alt":"Example"},
		      {"id":"gallery","type":"imageGallery","label":"Gallery","images":[{"url":"/image.svg","label":"Image","alt":"Example"}]}
		    ]}}},
		  {"type":"text","text":"后续正文"}
		]`,
	} {
		t.Run(names[index], func(t *testing.T) {
			var parts []generativeui.Part
			if err := json.Unmarshal([]byte(input), &parts); err != nil {
				t.Fatal(err)
			}
			encoded, err := json.Marshal(parts)
			if err != nil {
				t.Fatal(err)
			}
			var expected, actual any
			if err := json.Unmarshal([]byte(input), &expected); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(encoded, &actual); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(expected, actual) {
				t.Fatalf("parts JSON changed: %s", encoded)
			}
		})
	}
}

func TestPartsConstructedJSON(t *testing.T) {
	parts := []generativeui.Part{
		{Type: generativeui.PartTypeText, Text: ""},
		{Type: generativeui.PartTypeUI, ID: "card", Block: &generativeui.UIBlock{
			Block: generativeui.Block{ID: "card", InitialState: map[string]any{}},
			Tree:  &generativeui.UINode{Node: generativeui.Node{ID: "root", Type: "card", Label: "Root", Properties: &generativeui.CardProperties{}}},
		}},
	}
	encoded, err := json.Marshal(parts)
	if err != nil {
		t.Fatal(err)
	}
	var fields []map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &fields); err != nil {
		t.Fatal(err)
	}
	if string(fields[0]["text"]) != `""` || string(fields[0]["type"]) != `"text"` || len(fields[0]) != 2 {
		t.Fatalf("empty text part has wrong fields: %s", encoded)
	}
	var decoded []generativeui.Part
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded[1].Block.Tree.Children == nil {
		t.Fatal("card children must encode as [], not null")
	}
}

func TestPartsRejectInvalidShapes(t *testing.T) {
	for _, input := range []string{
		`{"kind":"text","text":"old discriminator"}`,
		`{"type":"unknown"}`,
		`{"type":"text"}`,
		`{"type":"text","text":null}`,
		`{"type":"ui","id":"x","block":null}`,
		`{"type":"ui","id":"x","block":{"id":"y","initialState":{},"tree":null}}`,
	} {
		var part generativeui.Part
		if err := json.Unmarshal([]byte(input), &part); err == nil {
			t.Errorf("accepted invalid part: %s", input)
		}
	}
	for _, input := range []string{
		`{"id":"root","type":"card","label":"Root"}`,
		`{"id":"root","type":"card","label":"Root","children":null}`,
		`{"id":"root","type":"card","label":"Root","children":[],"parentId":null}`,
		`{"id":"leaf","type":"checkbox","label":"Task","bind":"done","children":[]}`,
	} {
		var node generativeui.UINode
		if err := json.Unmarshal([]byte(input), &node); err == nil {
			t.Errorf("accepted invalid tree: %s", input)
		}
	}
	for _, part := range []generativeui.Part{
		{Type: "unknown"},
		{Type: generativeui.PartTypeUI, ID: "x"},
		{Type: generativeui.PartTypeUI, ID: "x", Block: &generativeui.UIBlock{Block: generativeui.Block{ID: "y"}}},
	} {
		if _, err := json.Marshal(part); err == nil {
			t.Errorf("encoded invalid part: %#v", part)
		}
	}
	leaf := generativeui.UINode{Node: generativeui.Node{ID: "leaf", Type: "checkbox", Label: "Task", Properties: &generativeui.CheckboxProperties{Bind: "done"}}, Children: []generativeui.UINode{}}
	if _, err := json.Marshal(leaf); err == nil {
		t.Fatal("encoded children on a leaf")
	}
}
