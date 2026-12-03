package validation

import (
	"fmt"

	"github.com/Infinitefft/Eterion/services/api/internal/generativeui/types"
)

func validateSlider(properties *types.SliderProperties, state map[string]any, label string) error {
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
