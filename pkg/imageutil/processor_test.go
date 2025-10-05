package imageutil

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"receipt-uploader/internal/model"
	"testing"
)

func TestValidateImage(t *testing.T) {
	tests := []struct {
		name      string
		imageData []byte
		wantErr   error
	}{
		{
			name:      "valid JPEG",
			imageData: createTestJPEG(t, 100, 100),
			wantErr:   nil,
		},
		{
			name:      "valid PNG",
			imageData: createTestPNG(t, 100, 100),
			wantErr:   nil,
		},
		{
			name:      "image too large",
			imageData: make([]byte, MaxImageSize+1),
			wantErr:   model.ErrImageTooLarge,
		},
		{
			name:      "invalid format",
			imageData: []byte("not an image"),
			wantErr:   model.ErrUnsupportedFormat,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ValidateImage(tt.imageData)
			if err != tt.wantErr {
				if tt.wantErr == nil || err == nil || !bytes.Contains([]byte(err.Error()), []byte(tt.wantErr.Error())) {
					t.Errorf("ValidateImage() error = %v, wantErr %v", err, tt.wantErr)
				}
			}
		})
	}
}

func TestCalculateDimensions(t *testing.T) {
	tests := []struct {
		name         string
		origWidth    int
		origHeight   int
		targetWidth  int
		targetHeight int
		wantWidth    int
		wantHeight   int
	}{
		{
			name:         "width only",
			origWidth:    1000,
			origHeight:   800,
			targetWidth:  500,
			targetHeight: 0,
			wantWidth:    500,
			wantHeight:   400,
		},
		{
			name:         "height only",
			origWidth:    1000,
			origHeight:   800,
			targetWidth:  0,
			targetHeight: 400,
			wantWidth:    500,
			wantHeight:   400,
		},
		{
			name:         "both dimensions - constrained by width",
			origWidth:    1000,
			origHeight:   800,
			targetWidth:  500,
			targetHeight: 500,
			wantWidth:    500,
			wantHeight:   400,
		},
		{
			name:         "both dimensions - constrained by height",
			origWidth:    800,
			origHeight:   1000,
			targetWidth:  500,
			targetHeight: 500,
			wantWidth:    400,
			wantHeight:   500,
		},
		{
			name:         "neither dimension",
			origWidth:    1000,
			origHeight:   800,
			targetWidth:  0,
			targetHeight: 0,
			wantWidth:    1000,
			wantHeight:   800,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotWidth, gotHeight := calculateDimensions(tt.origWidth, tt.origHeight, tt.targetWidth, tt.targetHeight)
			if gotWidth != tt.wantWidth || gotHeight != tt.wantHeight {
				t.Errorf("calculateDimensions() = (%d, %d), want (%d, %d)",
					gotWidth, gotHeight, tt.wantWidth, tt.wantHeight)
			}
		})
	}
}

func TestResize(t *testing.T) {
	// Create test image
	img := image.NewRGBA(image.Rect(0, 0, 1000, 800))

	tests := []struct {
		name         string
		targetWidth  int
		targetHeight int
		wantErr      bool
	}{
		{
			name:         "valid resize",
			targetWidth:  500,
			targetHeight: 400,
			wantErr:      false,
		},
		{
			name:         "resize width only",
			targetWidth:  500,
			targetHeight: 0,
			wantErr:      false,
		},
		{
			name:         "no resize",
			targetWidth:  1000,
			targetHeight: 800,
			wantErr:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resized, err := Resize(img, tt.targetWidth, tt.targetHeight)
			if (err != nil) != tt.wantErr {
				t.Errorf("Resize() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && resized == nil {
				t.Error("Resize() returned nil image")
			}
		})
	}
}

func TestDetectImageFormat(t *testing.T) {
	tests := []struct {
		name            string
		data            []byte
		wantContentType string
		wantFormat      string
	}{
		{
			name:            "JPEG",
			data:            []byte{0xFF, 0xD8, 0xFF, 0xE0},
			wantContentType: "image/jpeg",
			wantFormat:      "jpeg",
		},
		{
			name:            "PNG",
			data:            []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A},
			wantContentType: "image/png",
			wantFormat:      "png",
		},
		{
			name:            "GIF",
			data:            []byte{0x47, 0x49, 0x46, 0x38, 0x39, 0x61},
			wantContentType: "image/gif",
			wantFormat:      "gif",
		},
		{
			name:            "unknown",
			data:            []byte{0x00, 0x00, 0x00, 0x00},
			wantContentType: "",
			wantFormat:      "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotContentType, gotFormat := detectImageFormat(tt.data)
			if gotContentType != tt.wantContentType || gotFormat != tt.wantFormat {
				t.Errorf("detectImageFormat() = (%s, %s), want (%s, %s)",
					gotContentType, gotFormat, tt.wantContentType, tt.wantFormat)
			}
		})
	}
}

// Helper functions to create test images

func createTestJPEG(t *testing.T, width, height int) []byte {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	// Fill with a simple pattern
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.RGBA{uint8(x % 256), uint8(y % 256), 100, 255})
		}
	}

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 85}); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func createTestPNG(t *testing.T, width, height int) []byte {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	// Fill with a simple pattern
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.RGBA{uint8(x % 256), uint8(y % 256), 100, 255})
		}
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}
