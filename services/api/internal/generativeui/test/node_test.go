package generativeui_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/Infinitefft/Eterion/services/api/internal/generativeui"
)

func TestFlatNodeJSONCompatibility(t *testing.T) {
	cases := []struct {
		name       string
		json       string
		properties generativeui.NodeProperties
	}{
		{"card", `{"id":"root","parentId":null,"type":"card","label":"Root"}`, &generativeui.CardProperties{}},
		{"checkbox", `{"id":"check","parentId":"root","type":"checkbox","label":"Task","bind":"done"}`, &generativeui.CheckboxProperties{}},
		{"progress", `{"id":"progress","parentId":"root","type":"progress","label":"Progress","max":1,"valueFrom":{"fn":"countChecked","args":["done"]}}`, &generativeui.ProgressProperties{}},
		{"slider", `{"id":"slider","parentId":"root","type":"slider","label":"Price","bind":"price","min":0,"max":100,"step":1}`, &generativeui.SliderProperties{}},
		{"number", `{"id":"number","parentId":"root","type":"number","label":"Total","valueFrom":{"type":"variable","key":"price"}}`, &generativeui.NumberProperties{}},
		{"input", `{"id":"input","parentId":"root","type":"input","label":"Name","bind":"name","required":true,"minLength":0,"maxLength":100}`, &generativeui.InputProperties{}},
		{"select", `{"id":"select","parentId":"root","type":"select","label":"Level","bind":"level","required":true,"options":[{"label":"Beginner","value":"beginner"}]}`, &generativeui.SelectProperties{}},
		{"button", `{"id":"button","parentId":"root","type":"button","label":"Submit","keys":["name"],"promptTemplate":"Plan for {{name}}"}`, &generativeui.ButtonProperties{}},
		{"image", `{"id":"image","parentId":"root","type":"image","label":"Image","url":"/image.svg","alt":"Example"}`, &generativeui.ImageProperties{}},
		{"imageGallery", `{"id":"gallery","parentId":"root","type":"imageGallery","label":"Gallery","images":[{"url":"/image.svg","label":"Image","alt":"Example"}]}`, &generativeui.ImageGalleryProperties{}},
	}
	for _, sample := range cases {
		t.Run(sample.name, func(t *testing.T) {
			var node generativeui.FlatNode
			if err := json.Unmarshal([]byte(sample.json), &node); err != nil {
				t.Fatal(err)
			}
			if reflect.TypeOf(node.Properties) != reflect.TypeOf(sample.properties) {
				t.Fatalf("unexpected properties: %T", node.Properties)
			}
			encoded, err := json.Marshal(node)
			if err != nil {
				t.Fatal(err)
			}
			var expected, actual map[string]any
			if err := json.Unmarshal([]byte(sample.json), &expected); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(encoded, &actual); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(expected, actual) {
				t.Fatalf("wire JSON changed: %s", encoded)
			}
			// 直接编码 generativeui.Node 时没有 parentId，但属性仍位于顶层。
			base, err := json.Marshal(node.Node)
			if err != nil {
				t.Fatal(err)
			}
			var baseFields map[string]any
			if err := json.Unmarshal(base, &baseFields); err != nil {
				t.Fatal(err)
			}
			delete(expected, "parentId")
			if !reflect.DeepEqual(expected, baseFields) {
				t.Fatalf("node JSON changed: %s", base)
			}
		})
	}
}

func TestNodeJSONRejectsInvalidTypes(t *testing.T) {
	for _, input := range []string{
		`{"id":"x","type":"unknown","label":"X"}`,
		`{"id":"x","type":"slider","label":"X","min":"zero"}`,
		`{"id":"x","type":"checkbox","label":"X","parentId":3}`,
	} {
		var node generativeui.FlatNode
		if err := json.Unmarshal([]byte(input), &node); err == nil {
			t.Errorf("accepted invalid node: %s", input)
		}
	}
	for _, node := range []generativeui.Node{
		{ID: "x", Type: "slider", Label: "X", Properties: &generativeui.CheckboxProperties{}},
		{ID: "x", Type: "card", Label: "X"},
		{ID: "x", Type: "card", Label: "X", Properties: (*generativeui.CardProperties)(nil)},
	} {
		if _, err := json.Marshal(node); err == nil {
			t.Errorf("encoded invalid properties: %#v", node)
		}
	}
}
