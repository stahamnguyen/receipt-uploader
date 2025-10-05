package validator

import (
	"receipt-uploader/internal/model"
	"regexp"
)

var (
	// UUIDRegex validates UUID format
	UUIDRegex = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
)

// ValidateUUID checks if a string is a valid UUID
func ValidateUUID(id string) error {
	if !UUIDRegex.MatchString(id) {
		return model.ErrInvalidInput
	}
	return nil
}

// ValidateImageDimensions checks if requested dimensions are valid
func ValidateImageDimensions(width, height int) error {
	if width < 0 || height < 0 {
		return model.ErrInvalidDimensions
	}

	if width > 10000 || height > 10000 {
		return model.ErrInvalidDimensions
	}

	if width == 0 && height == 0 {
		return model.ErrInvalidDimensions
	}

	return nil
}
