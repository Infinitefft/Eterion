package types

import "encoding/json"

type ProgressProperties struct {
	Max       *float64        `json:"max,omitempty"`
	ValueFrom json.RawMessage `json:"valueFrom,omitempty"`
}

func (*ProgressProperties) nodeType() string { return "progress" }
