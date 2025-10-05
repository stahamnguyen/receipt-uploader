package model

// User represents a user in the system
type User struct {
	ID     string `json:"id"`
	APIKey string `json:"api_key"`
	Email  string `json:"email,omitempty"`
}

// UserStore represents the structure for storing users
type UserStore struct {
	Users map[string]User `json:"users"` // map[apiKey]User
}
