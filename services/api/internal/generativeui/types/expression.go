package types

type Value struct {
	Fn   string   `json:"fn"`
	Args []string `json:"args"`
}

type MathExpression struct {
	Type     string          `json:"type"`
	Value    *float64        `json:"value,omitempty"`
	Key      string          `json:"key,omitempty"`
	Operator string          `json:"operator,omitempty"`
	Left     *MathExpression `json:"left,omitempty"`
	Right    *MathExpression `json:"right,omitempty"`
}
