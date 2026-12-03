package types

import (
	"encoding/json"
	"fmt"
)

// Node 只保存公共信息；组件属性由各自的具体类型表达。
// Properties 是 Go 内部结构，JSON 编解码仍使用 MVP 的扁平字段。
type Node struct {
	ID         string         `json:"id"`
	Type       string         `json:"type"`
	Label      string         `json:"label"`
	Properties NodeProperties `json:"-"`
}

// 组件属性的具体类型限定在本包，保证 JSON 判别与属性类型一致。
type NodeProperties interface {
	nodeType() string
}

type FlatNode struct {
	Node
	ParentID *string `json:"parentId"`
}

func (node *Node) UnmarshalJSON(data []byte) error {
	var common struct {
		ID    string `json:"id"`
		Type  string `json:"type"`
		Label string `json:"label"`
	}
	if err := json.Unmarshal(data, &common); err != nil {
		return err
	}
	var properties NodeProperties
	switch common.Type {
	case "card":
		properties = &CardProperties{}
	case "checkbox":
		properties = &CheckboxProperties{}
	case "progress":
		properties = &ProgressProperties{}
	case "slider":
		properties = &SliderProperties{}
	case "number":
		properties = &NumberProperties{}
	case "input":
		properties = &InputProperties{}
	case "select":
		properties = &SelectProperties{}
	case "button":
		properties = &ButtonProperties{}
	case "image":
		properties = &ImageProperties{}
	case "imageGallery":
		properties = &ImageGalleryProperties{}
	default:
		return fmt.Errorf("unsupported node type: %q", common.Type)
	}
	if err := json.Unmarshal(data, properties); err != nil {
		return err
	}
	*node = Node{ID: common.ID, Type: common.Type, Label: common.Label, Properties: properties}
	return nil
}

func (node Node) jsonFields() (map[string]json.RawMessage, error) {
	if node.Properties == nil || node.Properties.nodeType() != node.Type {
		return nil, fmt.Errorf("node properties must match type: %q", node.Type)
	}
	data, err := json.Marshal(node.Properties)
	if err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}
	if fields == nil {
		return nil, fmt.Errorf("node properties must not be null")
	}
	for key, value := range map[string]string{"id": node.ID, "type": node.Type, "label": node.Label} {
		fields[key], _ = json.Marshal(value)
	}
	return fields, nil
}

func (node Node) MarshalJSON() ([]byte, error) {
	fields, err := node.jsonFields()
	if err != nil {
		return nil, err
	}
	return json.Marshal(fields)
}

// FlatNode 显式处理 parentId，避免嵌入 Node 的编解码方法吞掉父节点字段。
func (node *FlatNode) UnmarshalJSON(data []byte) error {
	var common Node
	if err := json.Unmarshal(data, &common); err != nil {
		return err
	}
	var relation struct {
		ParentID *string `json:"parentId"`
	}
	if err := json.Unmarshal(data, &relation); err != nil {
		return err
	}
	*node = FlatNode{Node: common, ParentID: relation.ParentID}
	return nil
}

func (node FlatNode) MarshalJSON() ([]byte, error) {
	fields, err := node.Node.jsonFields()
	if err != nil {
		return nil, err
	}
	parent, err := json.Marshal(node.ParentID)
	if err != nil {
		return nil, err
	}
	fields["parentId"] = parent
	return json.Marshal(fields)
}
