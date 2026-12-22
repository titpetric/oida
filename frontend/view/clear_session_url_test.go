package view

import (
	"testing"
)

// TestPage_ClearSessionURL drops the session and keeps the other filters.
func TestPage_ClearSessionURL(t *testing.T) {
	page := Page{
		Path:    "/debug/oida",
		Host:    "example.com",
		Session: "01ARZ3NDEKTSV4RRFFQ69G5FAV",
		Query:   "SELECT",
	}
	want := "/debug/oida/traces?host=example.com&q=SELECT"
	if got := page.ClearSessionURL(); got != want {
		t.Fatalf("ClearSessionURL is %q, want %q", got, want)
	}
}
