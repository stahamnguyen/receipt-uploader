package model

import "time"

// Receipt represents a receipt image with its metadata
type Receipt struct {
	ID               string    `json:"id"`
	UserID           string    `json:"user_id"`
	OriginalFilename string    `json:"original_filename"`
	StoragePath      string    `json:"storage_path"`
	UploadTimestamp  time.Time `json:"upload_timestamp"`
	ContentType      string    `json:"content_type"`
	OriginalWidth    int       `json:"original_width"`
	OriginalHeight   int       `json:"original_height"`
	FileSize         int64     `json:"file_size"`
}

// UploadResponse represents the response after uploading a receipt
type UploadResponse struct {
	Receipt Receipt `json:"receipt"`
	Message string  `json:"message,omitempty"`
}

// ErrorResponse represents a consistent error response format
type ErrorResponse struct {
	Error string `json:"error"`
	Code  string `json:"code"`
}

// ListReceiptsResponse represents the response for listing receipts
type ListReceiptsResponse struct {
	Receipts []Receipt `json:"receipts"`
	Total    int       `json:"total"`
}
