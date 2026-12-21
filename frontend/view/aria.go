package view

// currentPage returns the aria-current value of a navigation link.
func currentPage(active bool) string {
	if active {
		return "page"
	}
	return "false"
}

// sortAria returns the aria-sort value of a sortable column header.
func sortAria(active, ascending bool) string {
	switch {
	case !active:
		return "none"
	case ascending:
		return "ascending"
	default:
		return "descending"
	}
}
