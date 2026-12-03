package validation

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/Infinitefft/Eterion/services/api/internal/generativeui/types"
)

func validateImage(properties *types.ImageProperties, state map[string]any, label string) error {
	if err := validateImageItem(types.ImageItem{
		URL:   properties.URL,
		Label: label,
		Alt:   properties.Alt,
	}); err != nil {
		return err
	}
	return nil
}

func validateImageGallery(properties *types.ImageGalleryProperties, state map[string]any, label string) error {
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

func validateImageItem(image types.ImageItem) error {
	if strings.TrimSpace(image.Label) == "" || strings.TrimSpace(image.Alt) == "" {
		return fmt.Errorf("image label and alt are required")
	}
	// 允许站内根路径和 HTTP(S) 图片。Go 不下载图片，只校验交给浏览器的地址。
	if image.URL == "" || strings.TrimSpace(image.URL) != image.URL || strings.Contains(image.URL, "\\") {
		return fmt.Errorf("invalid image URL")
	}
	parsed, err := url.Parse(image.URL)
	if err != nil {
		return fmt.Errorf("invalid image URL: %w", err)
	}
	if strings.HasPrefix(image.URL, "/") && !strings.HasPrefix(image.URL, "//") {
		return nil
	}
	if (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Hostname() == "" || parsed.User != nil {
		return fmt.Errorf("image URL must use HTTP(S) or a root-relative path")
	}
	return nil
}
