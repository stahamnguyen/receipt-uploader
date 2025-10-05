package service

import (
	"bytes"
	"fmt"
	"io"
	"log/slog"
	"path/filepath"
	"receipt-uploader/internal/model"
	"receipt-uploader/internal/storage"
	"receipt-uploader/pkg/imageutil"
	"time"

	"github.com/google/uuid"
)

// ReceiptService handles business logic for receipt operations
type ReceiptService struct {
	storage *storage.FileSystemStorage
	logger  *slog.Logger
}

// NewReceiptService creates a new receipt service instance
func NewReceiptService(storage *storage.FileSystemStorage, logger *slog.Logger) *ReceiptService {
	return &ReceiptService{
		storage: storage,
		logger:  logger,
	}
}

// UploadReceipt processes and stores a new receipt image
func (s *ReceiptService) UploadReceipt(userID string, filename string, imageData []byte) (*model.Receipt, error) {
	s.logger.Info("uploading receipt",
		slog.String("user_id", userID),
		slog.String("filename", filename),
		slog.Int("size", len(imageData)))

	// Validate image
	imageInfo, err := imageutil.ValidateImage(imageData)
	if err != nil {
		s.logger.Warn("invalid image uploaded",
			slog.String("user_id", userID),
			slog.String("error", err.Error()))
		return nil, err
	}

	// Generate receipt ID
	receiptID := uuid.New().String()

	// Create receipt metadata
	receipt := &model.Receipt{
		ID:               receiptID,
		UserID:           userID,
		OriginalFilename: filename,
		UploadTimestamp:  time.Now().UTC(),
		ContentType:      imageInfo.ContentType,
		OriginalWidth:    imageInfo.Width,
		OriginalHeight:   imageInfo.Height,
	}

	// Save to storage
	reader := bytes.NewReader(imageData)
	if err := s.storage.Save(receipt, reader); err != nil {
		s.logger.Error("failed to save receipt",
			slog.String("receipt_id", receiptID),
			slog.String("error", err.Error()))
		return nil, fmt.Errorf("failed to save receipt: %w", err)
	}

	s.logger.Info("receipt uploaded successfully",
		slog.String("receipt_id", receiptID),
		slog.String("user_id", userID))

	return receipt, nil
}

// GetReceipt retrieves receipt metadata
func (s *ReceiptService) GetReceipt(userID, receiptID string) (*model.Receipt, error) {
	receipt, err := s.storage.Load(userID, receiptID)
	if err != nil {
		s.logger.Warn("failed to load receipt",
			slog.String("receipt_id", receiptID),
			slog.String("user_id", userID),
			slog.String("error", err.Error()))
		return nil, err
	}

	// Verify ownership
	if receipt.UserID != userID {
		s.logger.Warn("unauthorized receipt access attempt",
			slog.String("receipt_id", receiptID),
			slog.String("user_id", userID),
			slog.String("owner_id", receipt.UserID))
		return nil, model.ErrUnauthorized
	}

	return receipt, nil
}

// GetReceiptImage retrieves and optionally resizes a receipt image
func (s *ReceiptService) GetReceiptImage(userID, receiptID string, width, height int) (io.ReadCloser, string, error) {
	s.logger.Info("retrieving receipt image",
		slog.String("receipt_id", receiptID),
		slog.String("user_id", userID),
		slog.Int("width", width),
		slog.Int("height", height))

	// Get receipt metadata
	receipt, err := s.storage.Load(userID, receiptID)
	if err != nil {
		return nil, "", err
	}

	// Verify ownership
	if receipt.UserID != userID {
		s.logger.Warn("unauthorized image access attempt",
			slog.String("receipt_id", receiptID),
			slog.String("user_id", userID))
		return nil, "", model.ErrUnauthorized
	}

	// If no resize requested, return original
	if width == 0 && height == 0 {
		file, err := s.storage.LoadImage(userID, receiptID)
		if err != nil {
			return nil, "", err
		}
		return file, receipt.ContentType, nil
	}

	// Check if resized version exists
	ext := filepath.Ext(receipt.OriginalFilename)
	resizedFile, err := s.storage.LoadResizedImage(userID, receiptID, width, height, ext)
	if err == nil {
		s.logger.Info("serving cached resized image",
			slog.String("receipt_id", receiptID),
			slog.Int("width", width),
			slog.Int("height", height))
		return resizedFile, receipt.ContentType, nil
	}

	// Resize not cached, create it
	s.logger.Info("resizing image",
		slog.String("receipt_id", receiptID),
		slog.Int("width", width),
		slog.Int("height", height))

	originalFile, err := s.storage.LoadImage(userID, receiptID)
	if err != nil {
		return nil, "", err
	}
	defer originalFile.Close()

	// Decode image
	img, format, err := imageutil.DecodeImage(originalFile)
	if err != nil {
		s.logger.Error("failed to decode image",
			slog.String("receipt_id", receiptID),
			slog.String("error", err.Error()))
		return nil, "", err
	}

	// Resize image
	resizedImg, err := imageutil.Resize(img, width, height)
	if err != nil {
		s.logger.Error("failed to resize image",
			slog.String("receipt_id", receiptID),
			slog.String("error", err.Error()))
		return nil, "", err
	}

	// Encode resized image
	var buf bytes.Buffer
	if err := imageutil.EncodeImage(&buf, resizedImg, format); err != nil {
		s.logger.Error("failed to encode resized image",
			slog.String("receipt_id", receiptID),
			slog.String("error", err.Error()))
		return nil, "", err
	}

	// Cache the resized image
	if err := s.storage.SaveResized(userID, receiptID, width, height, bytes.NewReader(buf.Bytes()), ext); err != nil {
		s.logger.Warn("failed to cache resized image",
			slog.String("receipt_id", receiptID),
			slog.String("error", err.Error()))
		// Continue anyway, not critical
	}

	s.logger.Info("image resized successfully",
		slog.String("receipt_id", receiptID),
		slog.Int("width", width),
		slog.Int("height", height))

	return io.NopCloser(bytes.NewReader(buf.Bytes())), receipt.ContentType, nil
}

// ListUserReceipts returns all receipts for a user
func (s *ReceiptService) ListUserReceipts(userID string) ([]model.Receipt, error) {
	s.logger.Info("listing receipts",
		slog.String("user_id", userID))

	receipts, err := s.storage.ListUserReceipts(userID)
	if err != nil {
		s.logger.Error("failed to list receipts",
			slog.String("user_id", userID),
			slog.String("error", err.Error()))
		return nil, err
	}

	return receipts, nil
}

// DeleteReceipt removes a receipt and all associated files
func (s *ReceiptService) DeleteReceipt(userID, receiptID string) error {
	s.logger.Info("deleting receipt",
		slog.String("receipt_id", receiptID),
		slog.String("user_id", userID))

	// Verify ownership first
	receipt, err := s.storage.Load(userID, receiptID)
	if err != nil {
		return err
	}

	if receipt.UserID != userID {
		s.logger.Warn("unauthorized delete attempt",
			slog.String("receipt_id", receiptID),
			slog.String("user_id", userID))
		return model.ErrUnauthorized
	}

	if err := s.storage.Delete(userID, receiptID); err != nil {
		s.logger.Error("failed to delete receipt",
			slog.String("receipt_id", receiptID),
			slog.String("error", err.Error()))
		return err
	}

	s.logger.Info("receipt deleted successfully",
		slog.String("receipt_id", receiptID))

	return nil
}
