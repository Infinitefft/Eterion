package types

import (
	"encoding/json"
	"fmt"
)

type NumberProperties struct {
	ValueFrom json.RawMessage `json:"valueFrom,omitempty"`
}

func (*NumberProperties) nodeType() string { return "number" }

func (properties *NumberProperties) validate(state map[string]any, label string) error {
	// Number 的 valueFrom 是数学 AST，继续调用已有的表达式校验。
	var expression *MathExpression
	if err := json.Unmarshal(properties.ValueFrom, &expression); err != nil {
		return fmt.Errorf("decode number expression: %w", err)
	}

	count := 0
	if err := validateMathExpression(expression, state, 1, &count); err != nil {
		return err
	}
	return nil
}
