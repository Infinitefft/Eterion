package generativeui

import (
	"fmt"
	"math"
	"strings"

	"github.com/Infinitefft/Eterion/services/api/internal/generativeui/types"
)

func ValidateBlock(block types.Block) error {
	if strings.TrimSpace(block.ID) == "" {
		return fmt.Errorf("UI block id is required")
	}

	if block.InitialState == nil {
		return fmt.Errorf("initialState is required")
	}

	if len(block.InitialState) > 200 {
		return fmt.Errorf("too many state keys")
	}

	for key, value := range block.InitialState {
		if strings.TrimSpace(key) == "" {
			return fmt.Errorf("state key must not be empty")
		}

		// 类型 switch 检查 any 中实际保存的类型。
		// 交互状态允许布尔值、字符串和有限数字。
		switch value := value.(type) {
		case bool:
			// 布尔状态供复选框和 countChecked 使用。
		case string:
			// Input 和 Select 使用字符串状态。
			// 空字符串也是合法初始值，代表尚未填写或选择。
		case float64:
			// JSON 数字解码到 any 后是 float64。
			if math.IsNaN(value) || math.IsInf(value, 0) {
				return fmt.Errorf("state number must be finite: %q", key)
			}
		default:
			return fmt.Errorf("state must be boolean, string or number: %q", key)
		}
	}

	return nil
}

func ValidateFlatNode(
	node types.FlatNode,
	state map[string]any,
	nodes map[string]types.FlatNode,
) error {
	// nodes 是当前块已通过校验的节点，key 是节点自己的 ID。
	if len(nodes) >= 200 {
		return fmt.Errorf("UI node limit exceeded")
	}

	// 新节点不能覆盖已经接收的节点。
	if _, exists := nodes[node.ID]; exists {
		return fmt.Errorf("duplicate node id: %q", node.ID)
	}

	if node.ParentID == nil {
		// 根节点必须是第一个节点，一个块不能出现第二个根节点。
		if len(nodes) != 0 {
			return fmt.Errorf("UI block must have exactly one root")
		}
	} else {
		// 根据当前节点的 parentId，查找已经保存的父节点。
		parent, exists := nodes[*node.ParentID]
		if !exists {
			return fmt.Errorf("parent node must appear first: %q", *node.ParentID)
		}

		// 只有 Card 可以承载子节点。
		if parent.Type != "card" {
			return fmt.Errorf("parent node must be a card: %q", *node.ParentID)
		}

		// 当前节点先计为一层，每向上找到一个祖先再加一层。
		// 只沿父节点链检查，不遍历其他兄弟节点或整张卡片。
		depth := 1
		for {
			depth++
			if depth > 16 {
				return fmt.Errorf("UI tree exceeds depth limit")
			}

			if parent.ParentID == nil {
				break
			}

			// 集合里只有已通过校验的节点，因此祖先关系已经检查过。
			parent = nodes[*parent.ParentID]
		}
	}

	// 最后由节点类型检查公共字段和组件属性。
	// node.Node 取出 FlatNode 中嵌入的 Node。
	return node.Node.Validate(state)
}
