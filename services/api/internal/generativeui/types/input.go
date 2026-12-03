package types

import (
	"fmt"
)

type InputProperties struct {
	Bind      string `json:"bind,omitempty"`
	Required  bool   `json:"required,omitempty"`
	MinLength *int   `json:"minLength,omitempty"`
	MaxLength *int   `json:"maxLength,omitempty"`
}

func (*InputProperties) nodeType() string { return "input" }

func (properties *InputProperties) validate(state map[string]any, label string) error {
	// 初始值允许为空；这里检查声明，不检查用户是否已经填写完成。
	if _, ok := state[properties.Bind].(string); !ok {
		return fmt.Errorf("input must bind to string state: %q", properties.Bind)
	}

	if properties.MinLength != nil && *properties.MinLength < 0 {
		return fmt.Errorf("input minLength must not be negative")
	}

	if properties.MaxLength != nil && *properties.MaxLength < 0 {
		return fmt.Errorf("input maxLength must not be negative")
	}

	if properties.MinLength != nil && properties.MaxLength != nil &&
		*properties.MinLength > *properties.MaxLength {
		return fmt.Errorf("input minLength must not exceed maxLength")
	}
	return nil
}
