package view

import (
	"testing"
)

// TestPage_FunnelStepURL links the traces a step was recorded on.
func TestPage_FunnelStepURL(t *testing.T) {
	page := Page{Path: "/debug/oida"}
	want := "/debug/oida/traces?q=article%3Aread"
	if got := page.FunnelStepURL("article:read"); got != want {
		t.Fatalf("FunnelStepURL is %q, want %q", got, want)
	}

	page.Host = "example.com"
	want = "/debug/oida/traces?host=example.com&q=article%3Aread"
	if got := page.FunnelStepURL("article:read"); got != want {
		t.Fatalf("FunnelStepURL is %q, want %q", got, want)
	}
}
