package handlers

import (
	"net/http"

	"github.com/beng888/go-home/ui/pages"
)

// HomeHandler renders the home page with user data
func (a *App) HomeHandler(w http.ResponseWriter, r *http.Request) {
	a.renderPage(w, r, pages.Home(), "/")
}
