package middleware

import (
	"log/slog"
	"net/http"
	"receipt-uploader/internal/model"
	"sync"
	"time"
)

// RateLimiter implements a simple sliding window rate limiter
type RateLimiter struct {
	uploadLimit   int
	downloadLimit int
	window        time.Duration
	users         map[string]*userLimits
	mu            sync.RWMutex
	logger        *slog.Logger
}

type userLimits struct {
	uploads   []time.Time
	downloads []time.Time
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(uploadsPerHour, downloadsPerHour int, logger *slog.Logger) *RateLimiter {
	rl := &RateLimiter{
		uploadLimit:   uploadsPerHour,
		downloadLimit: downloadsPerHour,
		window:        time.Hour,
		users:         make(map[string]*userLimits),
		logger:        logger,
	}

	// Start cleanup goroutine
	go rl.cleanup()

	return rl
}

// UploadMiddleware rate limits upload requests
func (rl *RateLimiter) UploadMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, ok := GetUserID(r.Context())
		if !ok {
			// Should not happen if auth middleware is in place
			respondError(w, "Unauthorized", model.CodeUnauthorized, http.StatusUnauthorized)
			return
		}

		if !rl.allowUpload(userID) {
			rl.logger.Warn("upload rate limit exceeded",
				slog.String("user_id", userID))
			respondError(w, "Upload rate limit exceeded", "RATE_LIMIT_EXCEEDED", http.StatusTooManyRequests)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// DownloadMiddleware rate limits download requests
func (rl *RateLimiter) DownloadMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, ok := GetUserID(r.Context())
		if !ok {
			respondError(w, "Unauthorized", model.CodeUnauthorized, http.StatusUnauthorized)
			return
		}

		if !rl.allowDownload(userID) {
			rl.logger.Warn("download rate limit exceeded",
				slog.String("user_id", userID))
			respondError(w, "Download rate limit exceeded", "RATE_LIMIT_EXCEEDED", http.StatusTooManyRequests)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// allowUpload checks if upload is allowed for the user
func (rl *RateLimiter) allowUpload(userID string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	limits := rl.getUserLimits(userID)
	now := time.Now()

	// Remove expired entries
	limits.uploads = rl.filterExpired(limits.uploads, now)

	// Check limit
	if len(limits.uploads) >= rl.uploadLimit {
		return false
	}

	// Record this request
	limits.uploads = append(limits.uploads, now)
	return true
}

// allowDownload checks if download is allowed for the user
func (rl *RateLimiter) allowDownload(userID string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	limits := rl.getUserLimits(userID)
	now := time.Now()

	// Remove expired entries
	limits.downloads = rl.filterExpired(limits.downloads, now)

	// Check limit
	if len(limits.downloads) >= rl.downloadLimit {
		return false
	}

	// Record this request
	limits.downloads = append(limits.downloads, now)
	return true
}

// getUserLimits gets or creates user limits
func (rl *RateLimiter) getUserLimits(userID string) *userLimits {
	limits, exists := rl.users[userID]
	if !exists {
		limits = &userLimits{
			uploads:   make([]time.Time, 0),
			downloads: make([]time.Time, 0),
		}
		rl.users[userID] = limits
	}
	return limits
}

// filterExpired removes timestamps outside the time window
func (rl *RateLimiter) filterExpired(timestamps []time.Time, now time.Time) []time.Time {
	cutoff := now.Add(-rl.window)
	result := make([]time.Time, 0, len(timestamps))
	for _, t := range timestamps {
		if t.After(cutoff) {
			result = append(result, t)
		}
	}
	return result
}

// cleanup periodically removes old entries
func (rl *RateLimiter) cleanup() {
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		rl.mu.Lock()
		now := time.Now()
		for userID, limits := range rl.users {
			limits.uploads = rl.filterExpired(limits.uploads, now)
			limits.downloads = rl.filterExpired(limits.downloads, now)

			// Remove user entry if no recent activity
			if len(limits.uploads) == 0 && len(limits.downloads) == 0 {
				delete(rl.users, userID)
			}
		}
		rl.mu.Unlock()
	}
}
