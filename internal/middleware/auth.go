package middleware

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"time"

	"github.com/beng888/go-home/internal/types"
)

// AuthMiddleware authenticates users and adds user info to context
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userCookie, err := r.Cookie("user_data")
		if err != nil || userCookie.Value == "" {
			// User not authenticated, continue without user context
			next.ServeHTTP(w, r)
			return
		}

		// Decode and unmarshal user data from cookie
		user, err := decodeUserCookie(userCookie.Value)
		if err != nil {
			// Clear invalid cookie and continue
			ClearUserSession(w)
			next.ServeHTTP(w, r)
			return
		}

		// Add user to context
		ctx := context.WithValue(r.Context(), types.UserContextKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequireAuth middleware redirects unauthenticated users to login
func RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userCookie, err := r.Cookie("user_data")
		if err != nil || userCookie.Value == "" {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		// Verify the cookie contains valid user data
		user, err := decodeUserCookie(userCookie.Value)
		if err != nil {
			ClearUserSession(w)
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		// Add user to context and continue
		ctx := context.WithValue(r.Context(), types.UserContextKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// GetUserFromContext retrieves user from context
func GetUserFromContext(ctx context.Context) *types.User {
	if user, ok := ctx.Value(types.UserContextKey).(types.User); ok {
		return &user
	}
	return nil
}

// CreateUserSession creates a session for the authenticated user
func CreateUserSession(w http.ResponseWriter, r *http.Request, user *types.User) {
	// Encode user data for cookie storage
	userData, err := encodeUserCookie(user)
	if err != nil {
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "user_data",
		Value:    userData,
		Path:     "/",
		Expires:  time.Now().Add(24 * time.Hour),
		HttpOnly: true,
		Secure:   r.TLS != nil,
		SameSite: http.SameSiteLaxMode,
	})
}

// ClearUserSession removes the user session
func ClearUserSession(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     "user_data",
		Value:    "",
		Path:     "/",
		Expires:  time.Now().Add(-1 * time.Hour),
		HttpOnly: true,
	})
}

// encodeUserCookie encodes user data for cookie storage
func encodeUserCookie(user *types.User) (string, error) {
	userData, err := json.Marshal(user)
	if err != nil {
		return "", err
	}
	// Base64 encode to make it cookie-safe
	return base64.URLEncoding.EncodeToString(userData), nil
}

// decodeUserCookie decodes user data from cookie
func decodeUserCookie(cookieValue string) (types.User, error) {
	var user types.User

	// Base64 decode
	decoded, err := base64.URLEncoding.DecodeString(cookieValue)
	if err != nil {
		return user, err
	}

	// JSON unmarshal
	if err := json.Unmarshal(decoded, &user); err != nil {
		return user, err
	}

	return user, nil
}
