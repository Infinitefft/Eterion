package validation

import (
	"fmt"
	"strings"

	"github.com/Infinitefft/Eterion/services/api/internal/generativeui/types"
)

func ValidateNode(node types.Node, state map[string]any) error {
	if strings.TrimSpace(node.ID) == "" || strings.TrimSpace(node.Label) == "" {
		return fmt.Errorf("node id and label are required")
	}
	mismatch := fmt.Errorf("node properties must match type: %q", node.Type)
	switch properties := node.Properties.(type) {
	case *types.CardProperties:
		if properties == nil || node.Type != "card" {
			return mismatch
		}
		return nil
	case *types.CheckboxProperties:
		if properties == nil || node.Type != "checkbox" {
			return mismatch
		}
		return validateCheckbox(properties, state, node.Label)
	case *types.ProgressProperties:
		if properties == nil || node.Type != "progress" {
			return mismatch
		}
		return validateProgress(properties, state, node.Label)
	case *types.SliderProperties:
		if properties == nil || node.Type != "slider" {
			return mismatch
		}
		return validateSlider(properties, state, node.Label)
	case *types.NumberProperties:
		if properties == nil || node.Type != "number" {
			return mismatch
		}
		return validateNumber(properties, state, node.Label)
	case *types.InputProperties:
		if properties == nil || node.Type != "input" {
			return mismatch
		}
		return validateInput(properties, state, node.Label)
	case *types.SelectProperties:
		if properties == nil || node.Type != "select" {
			return mismatch
		}
		return validateSelect(properties, state, node.Label)
	case *types.ButtonProperties:
		if properties == nil || node.Type != "button" {
			return mismatch
		}
		return validateButton(properties, state, node.Label)
	case *types.ImageProperties:
		if properties == nil || node.Type != "image" {
			return mismatch
		}
		return validateImage(properties, state, node.Label)
	case *types.ImageGalleryProperties:
		if properties == nil || node.Type != "imageGallery" {
			return mismatch
		}
		return validateImageGallery(properties, state, node.Label)
	default:
		return mismatch
	}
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
	return ValidateNode(node.Node, state)
}
