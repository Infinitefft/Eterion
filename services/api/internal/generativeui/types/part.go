package types

import (
	"encoding/json"
	"fmt"
)

const (
	PartTypeText = "text"
	PartTypeUI   = "ui"
)

// Part 表示一条消息中有序排列的正文或 UI 块。
// Type 是片段判别字段，与组件节点自己的 Type 处于不同层级。
type Part struct {
	Type  string
	Text  string
	ID    string
	Block *UIBlock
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
