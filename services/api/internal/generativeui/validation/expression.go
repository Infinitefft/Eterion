package validation

import (
	"fmt"
	"math"

	"github.com/Infinitefft/Eterion/services/api/internal/generativeui/types"
)

func validateMathExpression(
	expression *types.MathExpression,
	state map[string]any,
	depth int,
	count *int,
) error {
	if expression == nil {
		return fmt.Errorf("math expression is required")
	}

	if depth > 16 || *count >= 200 {
		return fmt.Errorf("math expression exceeds depth or node limit")
	}

	*count = *count + 1

	switch expression.Type {
	case "constant":
		if expression.Value == nil {
			return fmt.Errorf("constant value is required")
		}

		value := *expression.Value
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return fmt.Errorf("constant value must be finite")
		}
	case "variable":
		if _, ok := state[expression.Key].(float64); !ok {
			return fmt.Errorf(
				"math variable must reference numeric state: %q",
				expression.Key,
			)
		}
	case "operator":
		// 白名单仅允许四则运算。
		switch expression.Operator {
		case "+", "-", "*", "/":
		default:
			return fmt.Errorf(
				"unsupported math operator: %q",
				expression.Operator,
			)
		}
		if err := validateMathExpression(
			expression.Left, state, depth+1, count,
		); err != nil {
			return err
		}

		if err := validateMathExpression(
			expression.Right, state, depth+1, count,
		); err != nil {
			return err
		}
	default:
		return fmt.Errorf(
			"unsupported math expression type: %q",
			expression.Type,
		)
	}

	return nil
}
