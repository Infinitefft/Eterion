package types

import (
	"fmt"
	"strings"
)

type ButtonProperties struct {
	Keys           []string `json:"keys,omitempty"`
	PromptTemplate string   `json:"promptTemplate,omitempty"`
}

func (*ButtonProperties) nodeType() string { return "button" }

func (properties *ButtonProperties) validate(state map[string]any, label string) error {
	if len(properties.Keys) == 0 {
		return fmt.Errorf("button keys must not be empty")
	}

	keys := make(map[string]struct{})
	for _, key := range properties.Keys {
		if _, exists := state[key]; !exists {
			return fmt.Errorf("button key must reference state: %q", key)
		}

		if _, exists := keys[key]; exists {
			return fmt.Errorf("duplicate button key: %q", key)
		}

		keys[key] = struct{}{}
	}

	if strings.TrimSpace(properties.PromptTemplate) == "" {
		return fmt.Errorf("button promptTemplate must not be empty")
	}

	// 只检查模板中的占位符，不在后端替换用户当前值。
	parts := strings.Split(properties.PromptTemplate, "{{")
	for _, part := range parts[1:] {
		key, _, found := strings.Cut(part, "}}")
		if !found {
			return fmt.Errorf("button placeholder is missing closing marker")
		}

		if _, exists := keys[key]; !exists {
			return fmt.Errorf("button placeholder must reference declared key: %q", key)
		}
	}
	return nil
}
