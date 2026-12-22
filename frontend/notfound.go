package frontend

import (
	"fmt"
	"net/http"

	"github.com/titpetric/oida/frontend/view"
)

// notFound answers a missing page with the navigation back to the dashboard.
func (h *handler) notFound(w http.ResponseWriter, r *http.Request) {
	page := view.NewPage(h.opts, h.tracer().Snapshot(), view.ViewNotFound, r)
	page.Title = "Not found"
	page.Refresh = 0

	switch negotiate(r) {
	case formatJSON:
		w.Header().Set("Content-Type", "text/json; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
		writeJSON(w, map[string]string{"error": "not found"})
	case formatText:
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprintf(w, "not found: %s\n", r.URL.Path)
	default:
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
		if err := view.NotFound(r.Context(), w, page, r.URL.Path); err != nil {
			h.tracer().ReportError(err)
		}
	}
}
