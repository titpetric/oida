package view

import (
	"context"
	"io"
)

// ViewNotFound is a missing page, rendered with the navigation so the reader
// can get back to the dashboard.
const ViewNotFound View = "notfound"

// NotFound renders a missing page with the navigation back to the dashboard.
func NotFound(ctx context.Context, w io.Writer, page Page, requestPath string) error {
	return notfound(page, requestPath).Render(ctx, w)
}
