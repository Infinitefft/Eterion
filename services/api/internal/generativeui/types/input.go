package types

type InputProperties struct {
	Bind      string `json:"bind,omitempty"`
	Required  bool   `json:"required,omitempty"`
	MinLength *int   `json:"minLength,omitempty"`
	MaxLength *int   `json:"maxLength,omitempty"`
}

func (*InputProperties) nodeType() string { return "input" }
