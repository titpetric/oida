package view

import (
	"net/url"
)

// DetailBackURL returns to the list or the session the reader came from,
// carrying the filters the detail view was opened with.
func (p Page) DetailBackURL() string {
	if p.Session != "" {
		return p.TracesPath() + "?" + url.Values{"session": {p.Session}}.Encode()
	}
	return p.URL(ViewList)
}

// DetailBackLabel names where the detail view goes back to.
func (p Page) DetailBackLabel() string {
	if p.Session != "" {
		return "← Session"
	}
	return "← Traces"
}
