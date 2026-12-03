package types

import (
	"fmt"
)

type ImageGalleryProperties struct {
	Images []ImageItem `json:"images,omitempty"`
}

type ImageItem struct {
	URL   string `json:"url"`
	Label string `json:"label"`
	Alt   string `json:"alt"`
}

func (*ImageGalleryProperties) nodeType() string { return "imageGallery" }

func (properties *ImageGalleryProperties) validate(state map[string]any, label string) error {
	if len(properties.Images) == 0 || len(properties.Images) > 200 {
		return fmt.Errorf("imageGallery must contain 1 to 200 images")
	}

	for _, image := range properties.Images {
		if err := validateImageItem(image); err != nil {
			return err
		}
	}
	return nil
}
