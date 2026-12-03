package types

type ImageProperties struct {
	URL string `json:"url,omitempty"`
	Alt string `json:"alt,omitempty"`
}

func (*ImageProperties) nodeType() string { return "image" }

func (properties *ImageProperties) validate(state map[string]any, label string) error {
	if err := validateImageItem(ImageItem{
		URL:   properties.URL,
		Label: label,
		Alt:   properties.Alt,
	}); err != nil {
		return err
	}
	return nil
}
