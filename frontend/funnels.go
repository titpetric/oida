package frontend

import (
	"context"
	"io"
	"net/http"

	"github.com/titpetric/oida/frontend/view"
	"github.com/titpetric/oida/model"
)

// serveFunnels renders the funnel DAG of the retained traces.
func (h *handler) serveFunnels(w http.ResponseWriter, r *http.Request) {
	snapshot := h.tracer().Snapshot()
	page := view.NewPage(h.opts, snapshot, view.ViewFunnels, r)
	page.Title = "Funnels"
	page.Refresh = 0

	traces := snapshot.Log
	if page.Host != "" {
		traces = view.Filter(traces, view.Page{Host: page.Host})
	}
	funnel := model.BuildFunnel(traces)

	switch negotiate(r) {
	case formatJSON:
		writeJSON(w, funnel)
	case formatText:
		view.FunnelsText(w, page, funnel)
	default:
		render := func(ctx context.Context, w io.Writer, page view.Page) error {
			return view.Funnels(ctx, w, page, funnel)
		}
		h.render(w, r, render, page)
	}
}
