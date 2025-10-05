package storage

import (
	"bytes"
	"os"
	"path/filepath"
	"receipt-uploader/internal/model"
	"testing"
	"time"
)

func TestFileSystemStorage(t *testing.T) {
	// Create temporary directory for testing
	tempDir, err := os.MkdirTemp("", "receipt-test-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tempDir)

	// Create storage instance
	fs, err := NewFileSystemStorage(tempDir)
	if err != nil {
		t.Fatal(err)
	}

	// Test Save
	t.Run("Save receipt", func(t *testing.T) {
		receipt := &model.Receipt{
			ID:               "test-receipt-1",
			UserID:           "user-1",
			OriginalFilename: "test.jpg",
			UploadTimestamp:  time.Now().UTC(),
			ContentType:      "image/jpeg",
			OriginalWidth:    800,
			OriginalHeight:   600,
		}

		imageData := []byte("test image data")
		reader := bytes.NewReader(imageData)

		if err := fs.Save(receipt, reader); err != nil {
			t.Fatalf("Save() error = %v", err)
		}

		// Verify file exists
		expectedPath := filepath.Join(tempDir, "user-1", "test-receipt-1", "original.jpg")
		if _, err := os.Stat(expectedPath); os.IsNotExist(err) {
			t.Error("Image file was not created")
		}

		// Verify metadata exists
		metadataPath := filepath.Join(tempDir, "user-1", "test-receipt-1", "metadata.json")
		if _, err := os.Stat(metadataPath); os.IsNotExist(err) {
			t.Error("Metadata file was not created")
		}
	})

	// Test Load
	t.Run("Load receipt", func(t *testing.T) {
		loaded, err := fs.Load("user-1", "test-receipt-1")
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}

		if loaded.ID != "test-receipt-1" {
			t.Errorf("Load() ID = %v, want test-receipt-1", loaded.ID)
		}
		if loaded.UserID != "user-1" {
			t.Errorf("Load() UserID = %v, want user-1", loaded.UserID)
		}
	})

	// Test LoadImage
	t.Run("Load image", func(t *testing.T) {
		reader, err := fs.LoadImage("user-1", "test-receipt-1")
		if err != nil {
			t.Fatalf("LoadImage() error = %v", err)
		}
		defer reader.Close()

		data := make([]byte, 15)
		n, _ := reader.Read(data)
		if string(data[:n]) != "test image data" {
			t.Errorf("LoadImage() data = %v, want 'test image data'", string(data[:n]))
		}
	})

	// Test Exists
	t.Run("Exists", func(t *testing.T) {
		exists, err := fs.Exists("user-1", "test-receipt-1")
		if err != nil {
			t.Fatalf("Exists() error = %v", err)
		}
		if !exists {
			t.Error("Exists() = false, want true")
		}

		exists, err = fs.Exists("user-1", "non-existent")
		if err != nil {
			t.Fatalf("Exists() error = %v", err)
		}
		if exists {
			t.Error("Exists() = true, want false for non-existent receipt")
		}
	})

	// Test ListUserReceipts
	t.Run("List user receipts", func(t *testing.T) {
		receipts, err := fs.ListUserReceipts("user-1")
		if err != nil {
			t.Fatalf("ListUserReceipts() error = %v", err)
		}

		if len(receipts) != 1 {
			t.Errorf("ListUserReceipts() count = %d, want 1", len(receipts))
		}
	})

	// Test Delete
	t.Run("Delete receipt", func(t *testing.T) {
		if err := fs.Delete("user-1", "test-receipt-1"); err != nil {
			t.Fatalf("Delete() error = %v", err)
		}

		exists, err := fs.Exists("user-1", "test-receipt-1")
		if err != nil {
			t.Fatalf("Exists() error = %v", err)
		}
		if exists {
			t.Error("Receipt still exists after deletion")
		}
	})

	// Test Load non-existent
	t.Run("Load non-existent", func(t *testing.T) {
		_, err := fs.Load("user-1", "non-existent")
		if err != model.ErrNotFound {
			t.Errorf("Load() error = %v, want ErrNotFound", err)
		}
	})
}
