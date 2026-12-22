package view

import (
	"net/url"
)

// StatURL links the traces a statistics row covers.
func (p Page) StatURL(host, name string) string {
	query := url.Values{"q": {name}}
	if host != "" {
		query.Set("host", host)
	}
	return p.TracesPath() + "?" + query.Encode()
}
