package handlers

import (
	"net/http"
	"os"

	"github.com/a-h/templ"
	"github.com/beng888/go-home/internal/middleware"
	"github.com/beng888/go-home/internal/utils"
	"github.com/beng888/go-home/ui/pages"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

type App struct {
	config     *oauth2.Config
	renderPage func(http.ResponseWriter, *http.Request, templ.Component, string)
}

func Handler() http.Handler {
	clientid := os.Getenv("GO_GOOGLE_OAUTH_CLIENT_ID")
	clientsecret := os.Getenv("GO_GOOGLE_OAUTH_CLIENT_SECRET")

	conf := &oauth2.Config{
		ClientID:     clientid,
		ClientSecret: clientsecret,
		RedirectURL:  os.Getenv("GO_GOOGLE_OAUTH_REDIRECT_URL"),
		Scopes:       []string{"email", "profile"},
		Endpoint:     google.Endpoint,
	}

	app := App{
		config:     conf,
		renderPage: utils.RenderPage,
	}

	mux := http.NewServeMux()
	utils.SetupAssetsRoutes(mux)

	// Public routes
	mux.Handle("GET /login", templ.Handler(pages.Login()))
	mux.HandleFunc("GET /auth/oauth", app.oAuthHandler)
	mux.HandleFunc("GET /auth/callback", app.oAuthCallbackHandler)
	mux.HandleFunc("GET /logout", app.LogoutHandler)

	// Protected routes - using RequireAuth middleware
	protectedMux := http.NewServeMux()

	protectedMux.Handle("GET /", middleware.RequireAuth(http.HandlerFunc(app.HomeHandler)))

	// Mount protected routes
	mux.Handle("/", protectedMux)

	// Apply the AuthMiddleware to all routes to add user context
	return middleware.AuthMiddleware(mux)
}
