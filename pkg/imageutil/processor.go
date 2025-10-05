package imageutil

import (
	"bytes"
	"fmt"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"receipt-uploader/internal/model"

	"golang.org/x/image/draw"
)

const (
	// MaxImageSize is the maximum allowed image file size (10MB)
	MaxImageSize = 10 * 1024 * 1024

	// MaxImageDimension is the maximum allowed dimension (width or height)
	MaxImageDimension = 10000

	// DefaultJPEGQuality is the default quality for JPEG compression
	DefaultJPEGQuality = 85
)

// ImageInfo contains information about an image
type ImageInfo struct {
	Width       int
	Height      int
	Format      string
	ContentType string
}

// ValidateImage checks if the uploaded file is a valid image
func ValidateImage(data []byte) (*ImageInfo, error) {
	if len(data) > MaxImageSize {
		return nil, model.ErrImageTooLarge
	}

	// Check magic numbers for supported formats
	contentType, format := detectImageFormat(data)
	if format == "" {
		return nil, model.ErrUnsupportedFormat
	}

	// Decode image to get dimensions
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", model.ErrInvalidImage, err)
	}

	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	if width > MaxImageDimension || height > MaxImageDimension {
		return nil, model.ErrInvalidDimensions
	}

	if width <= 0 || height <= 0 {
		return nil, model.ErrInvalidDimensions
	}

	return &ImageInfo{
		Width:       width,
		Height:      height,
		Format:      format,
		ContentType: contentType,
	}, nil
}

// Resize resizes an image while maintaining aspect ratio
func Resize(img image.Image, targetWidth, targetHeight int) (image.Image, error) {
	bounds := img.Bounds()
	originalWidth := bounds.Dx()
	originalHeight := bounds.Dy()

	// Calculate dimensions maintaining aspect ratio
	newWidth, newHeight := calculateDimensions(originalWidth, originalHeight, targetWidth, targetHeight)

	if newWidth <= 0 || newHeight <= 0 {
		return nil, model.ErrInvalidDimensions
	}

	// If dimensions are the same, return original
	if newWidth == originalWidth && newHeight == originalHeight {
		return img, nil
	}

	// Create new image with target dimensions
	dst := image.NewRGBA(image.Rect(0, 0, newWidth, newHeight))

	// Use high-quality scaling algorithm
	draw.CatmullRom.Scale(dst, dst.Rect, img, bounds, draw.Over, nil)

	return dst, nil
}

// EncodeImage encodes an image to the specified format
func EncodeImage(w io.Writer, img image.Image, format string) error {
	switch format {
	case "jpeg", "jpg":
		return jpeg.Encode(w, img, &jpeg.Options{Quality: DefaultJPEGQuality})
	case "png":
		return png.Encode(w, img)
	case "gif":
		return gif.Encode(w, img, nil)
	default:
		return model.ErrUnsupportedFormat
	}
}

// DecodeImage decodes an image from a reader
func DecodeImage(r io.Reader) (image.Image, string, error) {
	img, format, err := image.Decode(r)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %v", model.ErrInvalidImage, err)
	}
	return img, format, nil
}

// calculateDimensions calculates new dimensions maintaining aspect ratio
func calculateDimensions(origWidth, origHeight, targetWidth, targetHeight int) (int, int) {
	// If both dimensions specified, calculate proportional size
	if targetWidth > 0 && targetHeight > 0 {
		// Calculate which dimension constrains the resize more
		widthRatio := float64(targetWidth) / float64(origWidth)
		heightRatio := float64(targetHeight) / float64(origHeight)

		// Use the smaller ratio to ensure image fits within bounds
		if widthRatio < heightRatio {
			return targetWidth, int(float64(origHeight) * widthRatio)
		}
		return int(float64(origWidth) * heightRatio), targetHeight
	}

	// If only width specified
	if targetWidth > 0 {
		ratio := float64(targetWidth) / float64(origWidth)
		return targetWidth, int(float64(origHeight) * ratio)
	}

	// If only height specified
	if targetHeight > 0 {
		ratio := float64(targetHeight) / float64(origHeight)
		return int(float64(origWidth) * ratio), targetHeight
	}

	// If neither specified, return original dimensions
	return origWidth, origHeight
}

// detectImageFormat detects image format from magic numbers
func detectImageFormat(data []byte) (contentType, format string) {
	if len(data) < 4 {
		return "", ""
	}

	// JPEG
	if data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF {
		return "image/jpeg", "jpeg"
	}

	// PNG
	if len(data) >= 8 && data[0] == 0x89 && data[1] == 0x50 && data[2] == 0x4E && data[3] == 0x47 {
		return "image/png", "png"
	}

	// GIF
	if len(data) >= 6 && data[0] == 0x47 && data[1] == 0x49 && data[2] == 0x46 {
		return "image/gif", "gif"
	}

	return "", ""
}

// GetFileExtension returns the file extension for a given format
func GetFileExtension(format string) string {
	switch format {
	case "jpeg", "jpg":
		return ".jpg"
	case "png":
		return ".png"
	case "gif":
		return ".gif"
	default:
		return ""
	}
}
