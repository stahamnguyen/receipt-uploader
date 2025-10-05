package storage

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"receipt-uploader/internal/model"
	"sync"
)

// FileSystemStorage handles file-based storage operations
type FileSystemStorage struct {
	basePath string
	mu       sync.RWMutex
}

// NewFileSystemStorage creates a new file system storage instance
func NewFileSystemStorage(basePath string) (*FileSystemStorage, error) {
	// Ensure base directory exists
	if err := os.MkdirAll(basePath, 0755); err != nil {
		return nil, fmt.Errorf("failed to create base directory: %w", err)
	}

	return &FileSystemStorage{
		basePath: basePath,
	}, nil
}

// Save stores a receipt image and its metadata
func (fs *FileSystemStorage) Save(receipt *model.Receipt, imageData io.Reader) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()

	// Create user directory
	userDir := filepath.Join(fs.basePath, receipt.UserID)
	if err := os.MkdirAll(userDir, 0755); err != nil {
		return fmt.Errorf("failed to create user directory: %w", err)
	}

	// Create receipt directory
	receiptDir := filepath.Join(userDir, receipt.ID)
	if err := os.MkdirAll(receiptDir, 0755); err != nil {
		return fmt.Errorf("failed to create receipt directory: %w", err)
	}

	// Save image file
	ext := filepath.Ext(receipt.OriginalFilename)
	imagePath := filepath.Join(receiptDir, "original"+ext)

	imageFile, err := os.Create(imagePath)
	if err != nil {
		return fmt.Errorf("failed to create image file: %w", err)
	}
	defer imageFile.Close()

	written, err := io.Copy(imageFile, imageData)
	if err != nil {
		// Clean up on failure
		os.RemoveAll(receiptDir)
		return fmt.Errorf("failed to write image data: %w", err)
	}

	// Update file size
	receipt.FileSize = written
	receipt.StoragePath = imagePath

	// Save metadata
	metadataPath := filepath.Join(receiptDir, "metadata.json")
	if err := fs.saveMetadata(metadataPath, receipt); err != nil {
		// Clean up on failure
		os.RemoveAll(receiptDir)
		return fmt.Errorf("failed to save metadata: %w", err)
	}

	return nil
}

// SaveResized stores a resized version of an image
func (fs *FileSystemStorage) SaveResized(userID, receiptID string, width, height int, imageData io.Reader, ext string) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()

	receiptDir := filepath.Join(fs.basePath, userID, receiptID)
	resizedPath := filepath.Join(receiptDir, fmt.Sprintf("resized_%dx%d%s", width, height, ext))

	resizedFile, err := os.Create(resizedPath)
	if err != nil {
		return fmt.Errorf("failed to create resized image file: %w", err)
	}
	defer resizedFile.Close()

	if _, err := io.Copy(resizedFile, imageData); err != nil {
		os.Remove(resizedPath)
		return fmt.Errorf("failed to write resized image: %w", err)
	}

	return nil
}

// Load retrieves a receipt's metadata
func (fs *FileSystemStorage) Load(userID, receiptID string) (*model.Receipt, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()

	metadataPath := filepath.Join(fs.basePath, userID, receiptID, "metadata.json")

	data, err := os.ReadFile(metadataPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, model.ErrNotFound
		}
		return nil, fmt.Errorf("failed to read metadata: %w", err)
	}

	var receipt model.Receipt
	if err := json.Unmarshal(data, &receipt); err != nil {
		return nil, fmt.Errorf("failed to parse metadata: %w", err)
	}

	return &receipt, nil
}

// LoadImage retrieves the original image file
func (fs *FileSystemStorage) LoadImage(userID, receiptID string) (io.ReadCloser, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()

	// First get the metadata to find the correct extension
	receipt, err := fs.Load(userID, receiptID)
	if err != nil {
		return nil, err
	}

	file, err := os.Open(receipt.StoragePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, model.ErrNotFound
		}
		return nil, fmt.Errorf("failed to open image: %w", err)
	}

	return file, nil
}

// LoadResizedImage retrieves a resized image if it exists
func (fs *FileSystemStorage) LoadResizedImage(userID, receiptID string, width, height int, ext string) (io.ReadCloser, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()

	resizedPath := filepath.Join(fs.basePath, userID, receiptID, fmt.Sprintf("resized_%dx%d%s", width, height, ext))

	file, err := os.Open(resizedPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, model.ErrNotFound
		}
		return nil, fmt.Errorf("failed to open resized image: %w", err)
	}

	return file, nil
}

// Delete removes a receipt and all its associated files
func (fs *FileSystemStorage) Delete(userID, receiptID string) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()

	receiptDir := filepath.Join(fs.basePath, userID, receiptID)

	if err := os.RemoveAll(receiptDir); err != nil {
		return fmt.Errorf("failed to delete receipt: %w", err)
	}

	return nil
}

// Exists checks if a receipt exists
func (fs *FileSystemStorage) Exists(userID, receiptID string) (bool, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()

	receiptDir := filepath.Join(fs.basePath, userID, receiptID)

	_, err := os.Stat(receiptDir)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, fmt.Errorf("failed to check existence: %w", err)
	}

	return true, nil
}

// ListUserReceipts returns all receipts for a user
func (fs *FileSystemStorage) ListUserReceipts(userID string) ([]model.Receipt, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()

	userDir := filepath.Join(fs.basePath, userID)

	entries, err := os.ReadDir(userDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []model.Receipt{}, nil
		}
		return nil, fmt.Errorf("failed to read user directory: %w", err)
	}

	receipts := make([]model.Receipt, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		metadataPath := filepath.Join(userDir, entry.Name(), "metadata.json")
		data, err := os.ReadFile(metadataPath)
		if err != nil {
			// Skip invalid entries
			continue
		}

		var receipt model.Receipt
		if err := json.Unmarshal(data, &receipt); err != nil {
			// Skip corrupted metadata
			continue
		}

		receipts = append(receipts, receipt)
	}

	return receipts, nil
}

// saveMetadata writes receipt metadata to a JSON file
func (fs *FileSystemStorage) saveMetadata(path string, receipt *model.Receipt) error {
	data, err := json.MarshalIndent(receipt, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write metadata file: %w", err)
	}

	return nil
}
