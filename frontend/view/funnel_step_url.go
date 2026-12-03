package view

import (
	"net/url"
)

// FunnelStepURL links the traces a funnel step was recorded on.
func (p Page) FunnelStepURL(name string) string {
	return p.TracesPath() + "?" + url.Values{"q": {name}}.Encode()
}
