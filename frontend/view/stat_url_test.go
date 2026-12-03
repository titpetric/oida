package view

import (
	"testing"
)

// TestPage_StatURL carries the row host and name to the trace list.
func TestPage_StatURL(t *testing.T) {
	page := Page{Path: "/debug/oida"}
	want := "/debug/oida/traces?q=GET+%2Fusers%2F%7Bid%7D"
	if got := page.StatURL("", "GET /users/{id}"); got != want {
		t.Fatalf("StatURL is %q, want %q", got, want)
	}

	want = "/debug/oida/traces?host=example.com&q=GET+%2Fusers%2F%7Bid%7D"
	if got := page.StatURL("example.com", "GET /users/{id}"); got != want {
		t.Fatalf("StatURL is %q, want %q", got, want)
	}
}
