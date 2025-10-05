package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"receipt-uploader/internal/middleware"
	"receipt-uploader/internal/model"
	"receipt-uploader/internal/service"
	"receipt-uploader/pkg/validator"
	"strconv"

	"github.com/gorilla/mux"
)

const (
	maxMemory = 32 << 20 // 32 MB
)

// ReceiptHandler handles receipt-related HTTP requests
type ReceiptHandler struct {
	service *service.ReceiptService
	logger  *slog.Logger
}

// NewReceiptHandler creates a new receipt handler
func NewReceiptHandler(service *service.ReceiptService, logger *slog.Logger) *ReceiptHandler {
	return &ReceiptHandler{
		service: service,
		logger:  logger,
	}
}

// Upload handles receipt upload requests
// POST /api/receipts
func (h *ReceiptHandler) Upload(w http.ResponseWriter, r *http.Request) {
	// Get user ID from context
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		respondError(w, "Unauthorized", model.CodeUnauthorized, http.StatusUnauthorized)
		return
	}

	// Parse multipart form
	if err := r.ParseMultipartForm(maxMemory); err != nil {
		h.logger.Warn("failed to parse multipart form",
			slog.String("error", err.Error()))
		respondError(w, "Invalid multipart form", model.CodeInvalidInput, http.StatusBadRequest)
		return
	}

	// Get file from form
	file, header, err := r.FormFile("image")
	if err != nil {
		respondError(w, "Missing or invalid image file", model.CodeInvalidInput, http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Read file data
	imageData, err := io.ReadAll(file)
	if err != nil {
		h.logger.Error("failed to read uploaded file",
			slog.String("error", err.Error()))
		respondError(w, "Failed to read image file", model.CodeInternalServer, http.StatusInternalServerError)
		return
	}

	// Upload receipt
	receipt, err := h.service.UploadReceipt(userID, header.Filename, imageData)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	// Return response
	respondJSON(w, http.StatusCreated, model.UploadResponse{
		Receipt: *receipt,
		Message: "Receipt uploaded successfully",
	})
}

// Get handles receipt metadata retrieval
// GET /api/receipts/:id
func (h *ReceiptHandler) Get(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		respondError(w, "Unauthorized", model.CodeUnauthorized, http.StatusUnauthorized)
		return
	}

	vars := mux.Vars(r)
	receiptID := vars["id"]

	// Validate UUID
	if err := validator.ValidateUUID(receiptID); err != nil {
		respondError(w, "Invalid receipt ID format", model.CodeInvalidInput, http.StatusBadRequest)
		return
	}

	// Get receipt
	receipt, err := h.service.GetReceipt(userID, receiptID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, receipt)
}

// GetImage handles receipt image download with optional resizing
// GET /api/receipts/:id/image?width=X&height=Y
func (h *ReceiptHandler) GetImage(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		respondError(w, "Unauthorized", model.CodeUnauthorized, http.StatusUnauthorized)
		return
	}

	vars := mux.Vars(r)
	receiptID := vars["id"]

	// Validate UUID
	if err := validator.ValidateUUID(receiptID); err != nil {
		respondError(w, "Invalid receipt ID format", model.CodeInvalidInput, http.StatusBadRequest)
		return
	}

	// Parse query parameters
	width, height, err := parseImageDimensions(r)
	if err != nil {
		respondError(w, err.Error(), model.CodeInvalidInput, http.StatusBadRequest)
		return
	}

	// Validate dimensions
	if err := validator.ValidateImageDimensions(width, height); err != nil {
		respondError(w, "Invalid image dimensions", model.CodeInvalidDimensions, http.StatusBadRequest)
		return
	}

	// Get image
	imageReader, contentType, err := h.service.GetReceiptImage(userID, receiptID, width, height)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}
	defer imageReader.Close()

	// Set cache headers
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "public, max-age=31536000") // 1 year
	w.Header().Set("ETag", fmt.Sprintf(`"%s-%d-%d"`, receiptID, width, height))

	// Stream image to response
	if _, err := io.Copy(w, imageReader); err != nil {
		h.logger.Error("failed to stream image",
			slog.String("receipt_id", receiptID),
			slog.String("error", err.Error()))
	}
}

// List handles listing all receipts for a user
// GET /api/receipts
func (h *ReceiptHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		respondError(w, "Unauthorized", model.CodeUnauthorized, http.StatusUnauthorized)
		return
	}

	receipts, err := h.service.ListUserReceipts(userID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, model.ListReceiptsResponse{
		Receipts: receipts,
		Total:    len(receipts),
	})
}

// Delete handles receipt deletion
// DELETE /api/receipts/:id
func (h *ReceiptHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		respondError(w, "Unauthorized", model.CodeUnauthorized, http.StatusUnauthorized)
		return
	}

	vars := mux.Vars(r)
	receiptID := vars["id"]

	// Validate UUID
	if err := validator.ValidateUUID(receiptID); err != nil {
		respondError(w, "Invalid receipt ID format", model.CodeInvalidInput, http.StatusBadRequest)
		return
	}

	// Delete receipt
	if err := h.service.DeleteReceipt(userID, receiptID); err != nil {
		h.handleServiceError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// parseImageDimensions extracts and validates width/height from query parameters
func parseImageDimensions(r *http.Request) (width, height int, err error) {
	widthStr := r.URL.Query().Get("width")
	heightStr := r.URL.Query().Get("height")

	if widthStr != "" {
		width, err = strconv.Atoi(widthStr)
		if err != nil || width < 0 {
			return 0, 0, fmt.Errorf("invalid width parameter")
		}
	}

	if heightStr != "" {
		height, err = strconv.Atoi(heightStr)
		if err != nil || height < 0 {
			return 0, 0, fmt.Errorf("invalid height parameter")
		}
	}

	return width, height, nil
}

// handleServiceError maps service errors to HTTP responses
func (h *ReceiptHandler) handleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, model.ErrNotFound):
		respondError(w, "Receipt not found", model.CodeNotFound, http.StatusNotFound)
	case errors.Is(err, model.ErrUnauthorized):
		respondError(w, "Unauthorized access", model.CodeUnauthorized, http.StatusForbidden)
	case errors.Is(err, model.ErrInvalidImage):
		respondError(w, "Invalid image file", model.CodeInvalidImage, http.StatusBadRequest)
	case errors.Is(err, model.ErrImageTooLarge):
		respondError(w, "Image size exceeds maximum allowed", model.CodeImageTooLarge, http.StatusBadRequest)
	case errors.Is(err, model.ErrInvalidDimensions):
		respondError(w, "Invalid image dimensions", model.CodeInvalidDimensions, http.StatusBadRequest)
	case errors.Is(err, model.ErrUnsupportedFormat):
		respondError(w, "Unsupported image format", model.CodeUnsupportedFormat, http.StatusBadRequest)
	case errors.Is(err, model.ErrStorageFull):
		respondError(w, "Storage capacity exceeded", model.CodeStorageFull, http.StatusInsufficientStorage)
	default:
		h.logger.Error("internal server error",
			slog.String("error", err.Error()))
		respondError(w, "Internal server error", model.CodeInternalServer, http.StatusInternalServerError)
	}
}

// respondJSON sends a JSON response
func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		// Log error but can't change response at this point
		slog.Error("failed to encode JSON response", slog.Any("error", err))
	}
}

// respondError sends an error response
func respondError(w http.ResponseWriter, message, code string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(model.ErrorResponse{
		Error: message,
		Code:  code,
	})
}

// Health handles health check requests
// GET /health
func (h *ReceiptHandler) Health(w http.ResponseWriter, r *http.Request) {
	respondJSON(w, http.StatusOK, map[string]string{
		"status": "healthy",
	})
}

// CORS middleware for handling CORS headers
func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// SetupRoutes configures all HTTP routes
func SetupRoutes(
	handler *ReceiptHandler,
	authMiddleware *middleware.AuthMiddleware,
	rateLimiter *middleware.RateLimiter,
	logger *slog.Logger,
) http.Handler {
	router := mux.NewRouter()

	// Apply global middleware
	router.Use(middleware.RecoveryMiddleware(logger))
	router.Use(middleware.LoggingMiddleware(logger))
	router.Use(CORSMiddleware)

	// Health check endpoint (no auth required)
	router.HandleFunc("/health", handler.Health).Methods("GET")

	// API routes with authentication
	api := router.PathPrefix("/api").Subrouter()
	api.Use(authMiddleware.Middleware)

	// Receipt routes
	receipts := api.PathPrefix("/receipts").Subrouter()

	// Upload (with rate limiting)
	uploadHandler := http.HandlerFunc(handler.Upload)
	receipts.Handle("", rateLimiter.UploadMiddleware(uploadHandler)).Methods("POST")

	// List receipts
	receipts.HandleFunc("", handler.List).Methods("GET")

	// Get receipt metadata
	receipts.HandleFunc("/{id}", handler.Get).Methods("GET")

	// Delete receipt
	receipts.HandleFunc("/{id}", handler.Delete).Methods("DELETE")

	// Get receipt image (with rate limiting)
	imageHandler := http.HandlerFunc(handler.GetImage)
	receipts.Handle("/{id}/image", rateLimiter.DownloadMiddleware(imageHandler)).Methods("GET")

	return router
}
