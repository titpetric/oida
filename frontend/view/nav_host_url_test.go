package view

import (
	"testing"
)

// TestPage_NavHostURL keeps the funnel view on the funnel view.
func TestPage_NavHostURL(t *testing.T) {
	page := Page{Path: "/debug/oida", View: ViewFunnels, Host: "a.example"}
	if got, want := page.NavHostURL("b.example"), "/debug/oida/funnels?host=b.example"; got != want {
		t.Fatalf("NavHostURL is %q, want %q", got, want)
	}

	page = Page{Path: "/debug/oida", View: ViewStats}
	if got, want := page.NavHostURL("b.example"), "/debug/oida/stats?host=b.example"; got != want {
		t.Fatalf("NavHostURL is %q, want %q", got, want)
	}

	page = Page{Path: "/debug/oida", View: ViewList}
	if got, want := page.NavHostURL("b.example"), "/debug/oida/traces?host=b.example"; got != want {
		t.Fatalf("NavHostURL is %q, want %q", got, want)
	}
}
