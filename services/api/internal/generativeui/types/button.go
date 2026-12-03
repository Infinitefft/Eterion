package types

type ButtonProperties struct {
	Keys           []string `json:"keys,omitempty"`
	PromptTemplate string   `json:"promptTemplate,omitempty"`
}

func (*ButtonProperties) nodeType() string { return "button" }
