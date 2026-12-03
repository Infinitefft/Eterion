package types

import "encoding/json"

type NumberProperties struct {
	ValueFrom json.RawMessage `json:"valueFrom,omitempty"`
}

func (*NumberProperties) nodeType() string { return "number" }
