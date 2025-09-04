package types

type User struct {
	ID      string `json:"id"`
	Email   string `json:"email"`
	Name    string `json:"name"`
	Picture string `json:"picture"`
}

// contextKey is a type for context keys to avoid collisions
type contextKey string

const (
	UserContextKey contextKey = "user"
)
