package model

import "errors"

// Custom error types for different scenarios
var (
	// ErrNotFound indicates the requested resource was not found
	ErrNotFound = errors.New("resource not found")

	// ErrUnauthorized indicates the user is not authorized to access the resource
	ErrUnauthorized = errors.New("unauthorized access")

	// ErrInvalidImage indicates the uploaded file is not a valid image
	ErrInvalidImage = errors.New("invalid image file")

	// ErrStorageFull indicates storage capacity has been reached
	ErrStorageFull = errors.New("storage capacity exceeded")

	// ErrInvalidInput indicates invalid input parameters
	ErrInvalidInput = errors.New("invalid input")

	// ErrImageTooLarge indicates the image exceeds size limits
	ErrImageTooLarge = errors.New("image size exceeds maximum allowed")

	// ErrInvalidDimensions indicates image dimensions are invalid
	ErrInvalidDimensions = errors.New("invalid image dimensions")

	// ErrUnsupportedFormat indicates the image format is not supported
	ErrUnsupportedFormat = errors.New("unsupported image format")

	// ErrInternalServer indicates an internal server error
	ErrInternalServer = errors.New("internal server error")
)

// Error codes for API responses
const (
	CodeNotFound          = "NOT_FOUND"
	CodeUnauthorized      = "UNAUTHORIZED"
	CodeInvalidImage      = "INVALID_IMAGE"
	CodeStorageFull       = "STORAGE_FULL"
	CodeInvalidInput      = "INVALID_INPUT"
	CodeImageTooLarge     = "IMAGE_TOO_LARGE"
	CodeInvalidDimensions = "INVALID_DIMENSIONS"
	CodeUnsupportedFormat = "UNSUPPORTED_FORMAT"
	CodeInternalServer    = "INTERNAL_SERVER_ERROR"
)
