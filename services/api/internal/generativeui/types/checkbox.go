package types

import (
	"fmt"
)

type CheckboxProperties struct {
	Bind string `json:"bind,omitempty"`
}

func (*CheckboxProperties) nodeType() string { return "checkbox" }

func (properties *CheckboxProperties) validate(state map[string]any, label string) error {
	// bind 引用的状态必须是布尔值。
	if _, ok := state[properties.Bind].(bool); !ok {
		return fmt.Errorf("checkbox must bind to boolean state: %q", properties.Bind)
	}
	return nil
}
