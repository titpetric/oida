package view

// NavHostURL changes the host and keeps the funnel view on the funnel view.
func (p Page) NavHostURL(host string) string {
	if p.View == ViewFunnels {
		page := p
		page.Host = host
		return page.FunnelsURL()
	}
	return p.SwitchHostURL(host)
}
