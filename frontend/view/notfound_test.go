package view

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/titpetric/oida/model"
)

// TestNotFound names the missing path and links the dashboard.
func TestNotFound(t *testing.T) {
	var buffer bytes.Buffer
	page := Page{Path: "/debug/oida", Snapshot: model.Snapshot{Service: "test"}}
	if err := NotFound(context.Background(), &buffer, page, "/debug/oida/missing"); err != nil {
		t.Fatalf("render: %v", err)
	}
	for _, want := range []string{"/debug/oida/missing", "Back to the dashboard", "/debug/oida/traces", "/debug/oida/funnels"} {
		if !strings.Contains(buffer.String(), want) {
			t.Fatalf("the page is missing %q", want)
		}
	}
}
