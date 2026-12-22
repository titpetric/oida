package view

import (
	"testing"
)

// TestPage_StatsURL keeps the active host on the statistics link.
func TestPage_StatsURL(t *testing.T) {
	page := Page{Path: "/debug/oida"}
	if got := page.StatsURL(); got != "/debug/oida/stats" {
		t.Fatalf("StatsURL is %q", got)
	}
	page.Host = "example.com"
	if got, want := page.StatsURL(), "/debug/oida/stats?host=example.com"; got != want {
		t.Fatalf("StatsURL is %q, want %q", got, want)
	}
}
