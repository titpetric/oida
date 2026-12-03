package view

// NavHostURL changes the host and keeps a host aware view on itself.
func (p Page) NavHostURL(host string) string {
	page := p
	page.Host = host
	switch p.View {
	case ViewFunnels:
		return page.FunnelsURL()
	case ViewStats:
		return page.StatsURL()
	}
	return p.SwitchHostURL(host)
}
