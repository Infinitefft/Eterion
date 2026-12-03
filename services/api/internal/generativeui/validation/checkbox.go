package validation

import (
	"fmt"

	"github.com/Infinitefft/Eterion/services/api/internal/generativeui/types"
)

func validateCheckbox(properties *types.CheckboxProperties, state map[string]any, label string) error {
	// bind 引用的状态必须是布尔值。
	if _, ok := state[properties.Bind].(bool); !ok {
		return fmt.Errorf("checkbox must bind to boolean state: %q", properties.Bind)
	}
	return nil
}
