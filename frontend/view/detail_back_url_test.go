package view

import (
	"testing"
)

// TestPage_DetailBackURL returns to the session the reader came from.
func TestPage_DetailBackURL(t *testing.T) {
	page := Page{Path: "/debug/oida", Session: "01ARZ3NDEKTSV4RRFFQ69G5FAV"}
	if got, want := page.DetailBackURL(), "/debug/oida/traces?session=01ARZ3NDEKTSV4RRFFQ69G5FAV"; got != want {
		t.Fatalf("DetailBackURL is %q, want %q", got, want)
	}

	page = Page{Path: "/debug/oida", Host: "example.com", Query: "SELECT"}
	if got, want := page.DetailBackURL(), "/debug/oida/traces?host=example.com&q=SELECT"; got != want {
		t.Fatalf("DetailBackURL is %q, want %q", got, want)
	}
}

// TestPage_DetailBackLabel names the target of the back link.
func TestPage_DetailBackLabel(t *testing.T) {
	if got := (Page{Session: "01ARZ3NDEKTSV4RRFFQ69G5FAV"}).DetailBackLabel(); got != "← Session" {
		t.Fatalf("DetailBackLabel is %q", got)
	}
	if got := (Page{}).DetailBackLabel(); got != "← Traces" {
		t.Fatalf("DetailBackLabel is %q", got)
	}
}
