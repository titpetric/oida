package view

import "testing"

// TestCurrentPage marks the active link and keeps the inactive value valid.
func TestCurrentPage(t *testing.T) {
	if got := currentPage(true); got != "page" {
		t.Fatalf("currentPage(true) = %q", got)
	}
	if got := currentPage(false); got != "false" {
		t.Fatalf("currentPage(false) = %q", got)
	}
}

// TestSortAria reports whether and how a sortable column is sorted.
func TestSortAria(t *testing.T) {
	if got := sortAria(false, true); got != "none" {
		t.Fatalf("inactive sortAria = %q", got)
	}
	if got := sortAria(true, true); got != "ascending" {
		t.Fatalf("ascending sortAria = %q", got)
	}
	if got := sortAria(true, false); got != "descending" {
		t.Fatalf("descending sortAria = %q", got)
	}
}
