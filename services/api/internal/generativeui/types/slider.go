package types

import (
	"fmt"
)

type SliderProperties struct {
	Bind string   `json:"bind,omitempty"`
	Min  *float64 `json:"min,omitempty"`
	Max  *float64 `json:"max,omitempty"`
	Step *float64 `json:"step,omitempty"`
}

func (*SliderProperties) nodeType() string { return "slider" }

func (properties *SliderProperties) validate(state map[string]any, label string) error {
	if properties.Min == nil || properties.Max == nil || properties.Step == nil {
		return fmt.Errorf("slider min, max and step are required")
	}

	min := *properties.Min
	max := *properties.Max
	step := *properties.Step

	if min >= max {
		return fmt.Errorf("slider min must be less than max")
	}

	if step <= 0 {
		return fmt.Errorf("slider step must be positive")
	}

	value, ok := state[properties.Bind].(float64)
	if !ok {
		return fmt.Errorf("slider must bind to numeric state: %q", properties.Bind)
	}

	if value < min || value > max {
		return fmt.Errorf("slider initial value is outside range: %q", properties.Bind)
	}
	return nil
}
