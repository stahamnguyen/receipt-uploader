package middleware

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"receipt-uploader/internal/model"
	"strings"
	"sync"
)

type contextKey string

const (
	// UserIDContextKey is the key for storing user ID in request context
	UserIDContextKey contextKey = "user_id"
)

// AuthMiddleware handles API key authentication
type AuthMiddleware struct {
	users     map[string]model.User // map[apiKey]User
	usersPath string
	mu        sync.RWMutex
	logger    *slog.Logger
}

// NewAuthMiddleware creates a new authentication middleware
func NewAuthMiddleware(usersPath string, logger *slog.Logger) (*AuthMiddleware, error) {
	am := &AuthMiddleware{
		users:     make(map[string]model.User),
		usersPath: usersPath,
		logger:    logger,
	}

	if err := am.loadUsers(); err != nil {
		return nil, err
	}

	return am, nil
}

// Middleware returns the HTTP middleware handler
func (am *AuthMiddleware) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Extract API key from Authorization header
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			am.logger.Warn("missing authorization header",
				slog.String("path", r.URL.Path),
				slog.String("remote_addr", r.RemoteAddr))
			respondError(w, "Missing authorization header", model.CodeUnauthorized, http.StatusUnauthorized)
			return
		}

		// Extract Bearer token
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			am.logger.Warn("invalid authorization header format",
				slog.String("path", r.URL.Path))
			respondError(w, "Invalid authorization header format", model.CodeUnauthorized, http.StatusUnauthorized)
			return
		}

		apiKey := parts[1]

		// Validate API key
		user, err := am.validateAPIKey(apiKey)
		if err != nil {
			am.logger.Warn("invalid API key",
				slog.String("path", r.URL.Path),
				slog.String("remote_addr", r.RemoteAddr))
			respondError(w, "Invalid API key", model.CodeUnauthorized, http.StatusUnauthorized)
			return
		}

		// Add user ID to context
		ctx := context.WithValue(r.Context(), UserIDContextKey, user.ID)

		am.logger.Info("authenticated request",
			slog.String("user_id", user.ID),
			slog.String("path", r.URL.Path),
			slog.String("method", r.Method))

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// validateAPIKey checks if the API key is valid and returns the user
func (am *AuthMiddleware) validateAPIKey(apiKey string) (*model.User, error) {
	am.mu.RLock()
	defer am.mu.RUnlock()

	user, exists := am.users[apiKey]
	if !exists {
		return nil, model.ErrUnauthorized
	}

	return &user, nil
}

// loadUsers loads users from the JSON file
func (am *AuthMiddleware) loadUsers() error {
	// Create directory if it doesn't exist
	if err := os.MkdirAll(strings.TrimSuffix(am.usersPath, "/users.json"), 0755); err != nil {
		return err
	}

	data, err := os.ReadFile(am.usersPath)
	if err != nil {
		if os.IsNotExist(err) {
			// Create default users file
			return am.createDefaultUsers()
		}
		return err
	}

	var userStore model.UserStore
	if err := json.Unmarshal(data, &userStore); err != nil {
		return err
	}

	am.mu.Lock()
	am.users = userStore.Users
	am.mu.Unlock()

	am.logger.Info("loaded users", slog.Int("count", len(am.users)))

	return nil
}

// createDefaultUsers creates a default users file with sample users
func (am *AuthMiddleware) createDefaultUsers() error {
	defaultUsers := model.UserStore{
		Users: map[string]model.User{
			"test-api-key-user1": {
				ID:     "user-1",
				APIKey: "test-api-key-user1",
				Email:  "user1@example.com",
			},
			"test-api-key-user2": {
				ID:     "user-2",
				APIKey: "test-api-key-user2",
				Email:  "user2@example.com",
			},
		},
	}

	data, err := json.MarshalIndent(defaultUsers, "", "  ")
	if err != nil {
		return err
	}

	if err := os.WriteFile(am.usersPath, data, 0644); err != nil {
		return err
	}

	am.mu.Lock()
	am.users = defaultUsers.Users
	am.mu.Unlock()

	am.logger.Info("created default users file", slog.String("path", am.usersPath))

	return nil
}

// GetUserID extracts the user ID from the request context
func GetUserID(ctx context.Context) (string, bool) {
	userID, ok := ctx.Value(UserIDContextKey).(string)
	return userID, ok
}

func respondError(w http.ResponseWriter, message, code string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(model.ErrorResponse{
		Error: message,
		Code:  code,
	})
}
