package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

// Config holds application configuration
type Config struct {
	ServerPort        string    `json:"server_port"`
	StorageBasePath   string    `json:"storage_base_path"`
	MaxUploadSize     int64     `json:"max_upload_size"`
	JPEGQuality       int       `json:"jpeg_quality"`
	LogLevel          string    `json:"log_level"`
	AllowedImageTypes []string  `json:"allowed_image_types"`
	CacheSizes        []Size    `json:"cache_sizes"`
	UsersFilePath     string    `json:"users_file_path"`
	RateLimit         RateLimit `json:"rate_limit"`
}

// Size represents an image size for caching
type Size struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

// RateLimit holds rate limiting configuration
type RateLimit struct {
	UploadsPerHour   int `json:"uploads_per_hour"`
	DownloadsPerHour int `json:"downloads_per_hour"`
}

// DefaultConfig returns the default configuration
func DefaultConfig() *Config {
	return &Config{
		ServerPort:        "8080",
		StorageBasePath:   "./data/receipts",
		MaxUploadSize:     10 * 1024 * 1024, // 10MB
		JPEGQuality:       85,
		LogLevel:          "info",
		AllowedImageTypes: []string{"image/jpeg", "image/png", "image/gif"},
		CacheSizes: []Size{
			{Width: 150, Height: 0},  // thumbnail
			{Width: 800, Height: 0},  // medium
			{Width: 1920, Height: 0}, // large
		},
		UsersFilePath: "./data/users/users.json",
		RateLimit: RateLimit{
			UploadsPerHour:   100,
			DownloadsPerHour: 1000,
		},
	}
}

// Load loads configuration from file and environment variables
func Load(configPath string) (*Config, error) {
	cfg := DefaultConfig()

	// Try to load from file if path provided
	if configPath != "" {
		if err := loadFromFile(configPath, cfg); err != nil {
			return nil, fmt.Errorf("failed to load config file: %w", err)
		}
	}

	// Override with environment variables
	loadFromEnv(cfg)

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return cfg, nil
}

// loadFromFile loads configuration from a JSON file
func loadFromFile(path string, cfg *Config) error {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			// Config file doesn't exist, use defaults
			return nil
		}
		return err
	}

	return json.Unmarshal(data, cfg)
}

// loadFromEnv overrides configuration with environment variables
func loadFromEnv(cfg *Config) {
	if port := os.Getenv("PORT"); port != "" {
		cfg.ServerPort = port
	}

	if basePath := os.Getenv("STORAGE_BASE_PATH"); basePath != "" {
		cfg.StorageBasePath = basePath
	}

	if maxSize := os.Getenv("MAX_UPLOAD_SIZE"); maxSize != "" {
		if size, err := strconv.ParseInt(maxSize, 10, 64); err == nil {
			cfg.MaxUploadSize = size
		}
	}

	if logLevel := os.Getenv("LOG_LEVEL"); logLevel != "" {
		cfg.LogLevel = logLevel
	}

	if usersPath := os.Getenv("USERS_FILE_PATH"); usersPath != "" {
		cfg.UsersFilePath = usersPath
	}
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	if c.ServerPort == "" {
		return fmt.Errorf("server port is required")
	}

	if c.StorageBasePath == "" {
		return fmt.Errorf("storage base path is required")
	}

	if c.MaxUploadSize <= 0 {
		return fmt.Errorf("max upload size must be positive")
	}

	if c.JPEGQuality < 1 || c.JPEGQuality > 100 {
		return fmt.Errorf("JPEG quality must be between 1 and 100")
	}

	return nil
}
