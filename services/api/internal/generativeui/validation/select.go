package validation

import (
	"fmt"
	"strings"

	"github.com/Infinitefft/Eterion/services/api/internal/generativeui/types"
)

func validateSelect(properties *types.SelectProperties, state map[string]any, label string) error {
	value, ok := state[properties.Bind].(string)
	if !ok {
		return fmt.Errorf("select must bind to string state: %q", properties.Bind)
	}

	if len(properties.Options) == 0 {
		return fmt.Errorf("select options must not be empty")
	}

	values := make(map[string]struct{})
	for _, option := range properties.Options {
		// 空字符串保留给“未选择”，不能作为真实选项值。
		if strings.TrimSpace(option.Label) == "" ||
			strings.TrimSpace(option.Value) == "" {
			return fmt.Errorf("select option label and value must not be empty")
		}

		if _, exists := values[option.Value]; exists {
			return fmt.Errorf("duplicate select option value: %q", option.Value)
		}

		values[option.Value] = struct{}{}
	}

	if value != "" {
		if _, exists := values[value]; !exists {
			return fmt.Errorf("select initial value must match an option: %q", properties.Bind)
		}
	}
	return nil
}
