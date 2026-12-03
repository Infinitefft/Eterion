package types

import (
	"encoding/json"
	"fmt"
)

type ProgressProperties struct {
	Max       *float64        `json:"max,omitempty"`
	ValueFrom json.RawMessage `json:"valueFrom,omitempty"`
}

func (*ProgressProperties) nodeType() string { return "progress" }

func (properties *ProgressProperties) validate(state map[string]any, label string) error {
	if properties.Max == nil || *properties.Max <= 0 {
		return fmt.Errorf("progress max must be positive")
	}

	// Progress 的 valueFrom 使用 countChecked 格式。
	var expression Value
	if err := json.Unmarshal(properties.ValueFrom, &expression); err != nil {
		return fmt.Errorf("decode progress expression: %w", err)
	}

	if expression.Fn != "countChecked" {
		return fmt.Errorf("unsupported progress expression")
	}

	if expression.Args == nil {
		return fmt.Errorf("countChecked args are required")
	}

	for _, key := range expression.Args {
		if _, ok := state[key].(bool); !ok {
			return fmt.Errorf("progress must reference boolean state: %q", key)
		}
	}
	return nil
}
