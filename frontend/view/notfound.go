package view

import (
	"context"
	"io"
)

// NotFound renders a missing page with the navigation back to the dashboard.
func NotFound(ctx context.Context, w io.Writer, page Page, requestPath string) error {
	return notfound(page, requestPath).Render(ctx, w)
}
