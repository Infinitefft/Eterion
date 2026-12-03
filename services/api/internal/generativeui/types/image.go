package types

type ImageProperties struct {
	URL string `json:"url,omitempty"`
	Alt string `json:"alt,omitempty"`
}

func (*ImageProperties) nodeType() string { return "image" }
