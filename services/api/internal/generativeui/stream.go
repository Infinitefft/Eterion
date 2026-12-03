package generativeui

import (
	"encoding/json"
	"fmt"
)

// ContentStream 组装一条 Assistant 输出，不在不同回复之间共享。
type ContentStream struct {
	parser    *Parser
	parts     []Part
	events    []ContentEvent
	block     *UIBlock
	nodes     map[string]FlatNode
	blockIDs  map[string]struct{}
	skipBlock bool
	finished  bool
	failure   error
}

func NewContentStream() *ContentStream {
	stream := &ContentStream{
		parts:    []Part{},
		blockIDs: make(map[string]struct{}),
	}
	stream.parser = NewParser(stream.consume)
	return stream
}

// Push 即使返回错误，也会同时返回该次输入中已经接受的事件。
func (stream *ContentStream) Push(chunk string) ([]ContentEvent, error) {
	if stream.failure != nil {
		return nil, stream.failure
	}
	if stream.finished {
		return nil, fmt.Errorf("content stream is already finished")
	}
	stream.failure = stream.parser.Push(chunk)
	events := stream.events
	stream.events = nil
	return events, stream.failure
}

// Finish 只处理流末尾，不发布整轮完成事件；重复调用不会重复输出。
func (stream *ContentStream) Finish() ([]ContentEvent, error) {
	if stream.failure != nil {
		return nil, stream.failure
	}
	if stream.finished {
		return nil, nil
	}
	stream.finished = true
	stream.failure = stream.parser.Finish()
	events := stream.events
	stream.events = nil
	return events, stream.failure
}

// PartsJSON 返回独立字节快照，后续追加不会改变已交给调用方的数据。
func (stream *ContentStream) PartsJSON() (json.RawMessage, error) {
	return json.Marshal(stream.parts)
}

func (stream *ContentStream) rejectUI(err error) {
	stream.skipBlock = true
	event := ContentEvent{Type: "warning", Code: "invalid_ui", Message: err.Error()}
	if stream.block != nil {
		event.BlockID = stream.block.ID
	}
	stream.events = append(stream.events, event)
}

func (stream *ContentStream) consume(part ParsedPart) error {
	switch part.Kind {
	case "text":
		last := len(stream.parts) - 1
		if last >= 0 && stream.parts[last].Type == PartTypeText {
			stream.parts[last].Text += part.Text
		} else {
			stream.parts = append(stream.parts, Part{Type: PartTypeText, Text: part.Text})
		}
		stream.events = append(stream.events, ContentEvent{Type: "text.delta", Text: part.Text})
	case "ui.start":
		// 标记只切换解析状态，合法块头到达后才建立展示片段。
		stream.block = nil
		stream.nodes = make(map[string]FlatNode)
		stream.skipBlock = false
	case "ui.line":
		if stream.skipBlock {
			return nil
		}
		if stream.block == nil {
			var block Block
			if err := json.Unmarshal([]byte(part.Text), &block); err != nil {
				stream.rejectUI(fmt.Errorf("decode UI block: %w", err))
				return nil
			}
			if err := ValidateBlock(block); err != nil {
				stream.rejectUI(err)
				return nil
			}
			if _, exists := stream.blockIDs[block.ID]; exists {
				stream.rejectUI(fmt.Errorf("duplicate UI block id: %q", block.ID))
				return nil
			}
			stream.blockIDs[block.ID] = struct{}{}
			stream.block = &UIBlock{Block: block}
			stream.parts = append(stream.parts, Part{Type: PartTypeUI, ID: block.ID, Block: stream.block})
			stream.events = append(stream.events, ContentEvent{Type: "ui.start", Block: &block})
			return nil
		}

		var node FlatNode
		if err := json.Unmarshal([]byte(part.Text), &node); err != nil {
			stream.rejectUI(fmt.Errorf("decode UI node: %w", err))
			return nil
		}
		if err := ValidateFlatNode(node, stream.block.InitialState, stream.nodes); err != nil {
			stream.rejectUI(err)
			return nil
		}
		stream.nodes[node.ID] = node
		stream.block.Tree = appendStreamNode(stream.block.Tree, node)
		stream.events = append(stream.events, ContentEvent{Type: "ui.node", BlockID: stream.block.ID, Node: &node})
	case "ui.end":
		if !stream.skipBlock && (stream.block == nil || len(stream.nodes) == 0) {
			stream.rejectUI(fmt.Errorf("UI block must contain a root node"))
		}
		if stream.block != nil {
			stream.events = append(stream.events, ContentEvent{Type: "ui.end", BlockID: stream.block.ID})
		}
	default:
		return fmt.Errorf("unsupported parsed part: %q", part.Kind)
	}
	return nil
}

func appendStreamNode(tree *UINode, incoming FlatNode) *UINode {
	node := UINode{Node: incoming.Node}
	if node.Type == "card" {
		node.Children = []UINode{}
	}
	if tree == nil {
		return &node
	}

	// 与 MVP 相同：父节点已通过校验，按树中位置追加，保留同级到达顺序。
	var visit func(UINode) UINode
	visit = func(current UINode) UINode {
		if current.Type != "card" {
			return current
		}
		children := make([]UINode, len(current.Children))
		copy(children, current.Children)
		if current.ID == *incoming.ParentID {
			current.Children = append(children, node)
		} else {
			for index, child := range children {
				children[index] = visit(child)
			}
			current.Children = children
		}
		return current
	}
	updated := visit(*tree)
	return &updated
}
