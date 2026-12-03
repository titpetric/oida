package view

import (
	"net/url"
)

// FunnelStepURL links the traces a funnel step was recorded on.
func (p Page) FunnelStepURL(name string) string {
	query := url.Values{"q": {name}}
	if p.Host != "" {
		query.Set("host", p.Host)
	}
	return p.TracesPath() + "?" + query.Encode()
}
