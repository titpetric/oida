package view

// ClearSessionURL returns to the list with the session filter dropped.
func (p Page) ClearSessionURL() string {
	page := p
	page.Session = ""
	return page.URL(ViewList)
}
