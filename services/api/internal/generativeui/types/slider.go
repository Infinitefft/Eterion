package types

type SliderProperties struct {
	Bind string   `json:"bind,omitempty"`
	Min  *float64 `json:"min,omitempty"`
	Max  *float64 `json:"max,omitempty"`
	Step *float64 `json:"step,omitempty"`
}

func (*SliderProperties) nodeType() string { return "slider" }
