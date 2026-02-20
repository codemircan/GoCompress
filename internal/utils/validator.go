package utils

import (
	"fmt"
	"net/http"
	"slices"

	"github.com/jules/image-comp-service/pkg/constants"
)

var allowedContentTypes = []string{
	"image/jpeg",
	"image/png",
	"image/webp",
}

// ValidateImage checks if the file type is allowed and the size is within limits.
// It uses the provided data to sniff the content type.
func ValidateImage(data []byte, size int64) error {
	if size > constants.MaxUploadSize {
		return fmt.Errorf("file size %d exceeds maximum limit of %d bytes", size, constants.MaxUploadSize)
	}

	contentType := http.DetectContentType(data)
	if !slices.Contains(allowedContentTypes, contentType) {
		return fmt.Errorf("content type %s is not supported. Allowed: %v", contentType, allowedContentTypes)
	}

	return nil
}

// CheckDimensions ensures the requested resize dimensions are reasonable
func CheckDimensions(width, height int) error {
	if width > constants.MaxDimension || height > constants.MaxDimension {
		return fmt.Errorf("requested dimensions %dx%d exceed maximum limit of %d", width, height, constants.MaxDimension)
	}
	if width < 0 || height < 0 {
		return fmt.Errorf("dimensions cannot be negative")
	}
	return nil
}
