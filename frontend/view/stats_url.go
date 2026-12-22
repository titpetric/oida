package view

import (
	"net/url"
)

// StatsURL links the statistics view, narrowed to the active host.
func (p Page) StatsURL() string {
	path := p.Path + "/stats"
	if p.Host == "" {
		return path
	}
	return path + "?" + url.Values{"host": {p.Host}}.Encode()
}
