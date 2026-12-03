package types

type SelectProperties struct {
	Bind     string         `json:"bind,omitempty"`
	Required bool           `json:"required,omitempty"`
	Options  []SelectOption `json:"options,omitempty"`
}

type SelectOption struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

func (*SelectProperties) nodeType() string { return "select" }
