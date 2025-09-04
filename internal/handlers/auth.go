package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"golang.org/x/oauth2"

	"github.com/beng888/go-home/internal/middleware"
	"github.com/beng888/go-home/internal/types"
	"github.com/beng888/go-home/ui/pages"
)

// Remove the local User struct and use middleware.User instead

// oAuthHandler initiates the OAuth flow
func (a *App) oAuthHandler(w http.ResponseWriter, r *http.Request) {
	state := generateStateToken()
	url := a.config.AuthCodeURL(state, oauth2.AccessTypeOffline)
	http.Redirect(w, r, url, http.StatusTemporaryRedirect)
}

// oAuthCallbackHandler handles the OAuth callback
func (a *App) oAuthCallbackHandler(w http.ResponseWriter, r *http.Request) {
	if err := r.URL.Query().Get("error"); err != "" {
		http.Error(w, fmt.Sprintf("OAuth error: %s", err), http.StatusBadRequest)
		return
	}

	code := r.URL.Query().Get("code")
	if code == "" {
		http.Error(w, "Authorization code not provided", http.StatusBadRequest)
		return
	}

	token, err := a.config.Exchange(r.Context(), code)
	if err != nil {
		http.Error(w, fmt.Sprintf("Token exchange failed: %v", err), http.StatusBadRequest)
		return
	}

	user, err := a.getUserInfo(r.Context(), token)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get user info: %v", err), http.StatusInternalServerError)
		return
	}

	// Store user session using middleware function
	middleware.CreateUserSession(w, r, user)

	// Redirect to home page after successful login
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// getUserInfo retrieves user information from Google API
func (a *App) getUserInfo(ctx context.Context, token *oauth2.Token) (*types.User, error) {
	client := a.config.Client(ctx, token)
	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("google API returned status: %s", resp.Status)
	}

	var user types.User
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, err
	}

	return &user, nil
}

// LogoutHandler handles user logout
func (a *App) LogoutHandler(w http.ResponseWriter, r *http.Request) {
	middleware.ClearUserSession(w)

	a.renderPage(w, r, pages.Login(), "/login")
}

// generateStateToken generates a state token for OAuth flow
func generateStateToken() string {
	return fmt.Sprintf("st-%d", time.Now().UnixNano())
}
