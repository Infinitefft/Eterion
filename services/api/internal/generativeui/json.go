package generativeui

import (
	"encoding/json"
	"fmt"
)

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

func (part Part) MarshalJSON() ([]byte, error) {
	switch part.Type {
	case PartTypeText:
		return json.Marshal(struct {
			Type string `json:"type"`
			Text string `json:"text"`
		}{part.Type, part.Text})
	case PartTypeUI:
		if part.Block == nil || part.ID == "" || part.ID != part.Block.ID {
			return nil, fmt.Errorf("UI part id must match its block id")
		}
		return json.Marshal(struct {
			Type  string   `json:"type"`
			ID    string   `json:"id"`
			Block *UIBlock `json:"block"`
		}{part.Type, part.ID, part.Block})
	default:
		return nil, fmt.Errorf("unsupported part type: %q", part.Type)
	}
}

func (part *Part) UnmarshalJSON(data []byte) error {
	var received struct {
		Type  string   `json:"type"`
		Text  *string  `json:"text"`
		ID    string   `json:"id"`
		Block *UIBlock `json:"block"`
	}
	if err := json.Unmarshal(data, &received); err != nil {
		return err
	}
	switch received.Type {
	case PartTypeText:
		if received.Text == nil {
			return fmt.Errorf("text part requires text")
		}
		*part = Part{Type: PartTypeText, Text: *received.Text}
	case PartTypeUI:
		if received.Block == nil || received.ID == "" || received.ID != received.Block.ID {
			return fmt.Errorf("UI part id must match its block id")
		}
		*part = Part{Type: PartTypeUI, ID: received.ID, Block: received.Block}
	default:
		return fmt.Errorf("unsupported part type: %q", received.Type)
	}
	return nil
}

func (node UINode) MarshalJSON() ([]byte, error) {
	fields, err := node.Node.jsonFields()
	if err != nil {
		return nil, err
	}
	if node.Type == "card" {
		children := node.Children
		if children == nil {
			children = []UINode{}
		}
		encoded, err := json.Marshal(children)
		if err != nil {
			return nil, err
		}
		fields["children"] = encoded
	} else if node.Children != nil {
		return nil, fmt.Errorf("only card nodes can contain children")
	}
	return json.Marshal(fields)
}

func (node *UINode) UnmarshalJSON(data []byte) error {
	var common Node
	if err := json.Unmarshal(data, &common); err != nil {
		return err
	}
	var structure struct {
		Children json.RawMessage `json:"children"`
		ParentID json.RawMessage `json:"parentId"`
	}
	if err := json.Unmarshal(data, &structure); err != nil {
		return err
	}
	if len(structure.ParentID) != 0 {
		return fmt.Errorf("tree nodes must not contain parentId")
	}
	var children []UINode
	if common.Type == "card" {
		if len(structure.Children) == 0 {
			return fmt.Errorf("card nodes require a children array")
		}
		if err := json.Unmarshal(structure.Children, &children); err != nil {
			return err
		}
		if children == nil {
			return fmt.Errorf("card nodes require a children array")
		}
	} else if len(structure.Children) != 0 {
		return fmt.Errorf("only card nodes can contain children")
	}
	*node = UINode{Node: common, Children: children}
	return nil
}
