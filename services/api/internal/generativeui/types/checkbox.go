package types

type CheckboxProperties struct {
	Bind string `json:"bind,omitempty"`
}

func (*CheckboxProperties) nodeType() string { return "checkbox" }
