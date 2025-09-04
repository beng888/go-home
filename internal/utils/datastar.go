package utils

import (
	"net/http"
	"strings"

	"github.com/a-h/templ"
	"github.com/starfederation/datastar-go/datastar"
)

// RenderPage renders a templ page with SPA behavior for DataStar requests
func RenderPage(w http.ResponseWriter, r *http.Request, component templ.Component, path string) {
	// Check if this is a DataStar request by looking for the datastar query parameter
	if r.URL.Query().Get("datastar") != "" {
		sse := datastar.NewSSE(w, r)
		sse.PatchElementTempl(component)

		// Clean the path to remove any query parameters for the history state
		cleanPath := strings.Split(path, "?")[0]
		sse.ExecuteScript("window.history.pushState(null, '', '" + cleanPath + "');")
		return
	}

	// For regular requests, just render the component
	component.Render(r.Context(), w)
}
