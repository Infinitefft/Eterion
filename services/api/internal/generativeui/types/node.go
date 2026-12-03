package types

import (
	"fmt"
	"strings"
)

// Node 只保存公共信息；组件属性由各自的具体类型表达。
// Properties 是 Go 内部结构，JSON 编解码仍使用 MVP 的扁平字段。
type Node struct {
	ID         string         `json:"id"`
	Type       string         `json:"type"`
	Label      string         `json:"label"`
	Properties NodeProperties `json:"-"`
}

// 组件属性和校验一起扩展；未导出的方法将实现限定在本包。
type NodeProperties interface {
	nodeType() string
	validate(state map[string]any, label string) error
}

type FlatNode struct {
	Node
	ParentID *string `json:"parentId"`
}

// Validate 检查节点公共字段与具体组件属性，不涉及树的父子关系。
func (node Node) Validate(state map[string]any) error {
	if strings.TrimSpace(node.ID) == "" || strings.TrimSpace(node.Label) == "" {
		return fmt.Errorf("node id and label are required")
	}
	if node.Properties == nil || node.Properties.nodeType() != node.Type {
		return fmt.Errorf("node properties must match type: %q", node.Type)
	}
	return node.Properties.validate(state, node.Label)
}
