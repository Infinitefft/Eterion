package types

type ImageGalleryProperties struct {
	Images []ImageItem `json:"images,omitempty"`
}

type ImageItem struct {
	URL   string `json:"url"`
	Label string `json:"label"`
	Alt   string `json:"alt"`
}

func (*ImageGalleryProperties) nodeType() string { return "imageGallery" }
