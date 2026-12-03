package types

import (
	"encoding/json"
	"fmt"
)

// UINode 是保存和展示使用的递归树；传输节点的 parentId 不进入树。
type UINode struct {
	Node
	Children []UINode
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
