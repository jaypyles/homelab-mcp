package mcpproxy

import "net/http"

type staticHeaderRoundTripper struct {
	base    http.RoundTripper
	headers http.Header
}

func (t staticHeaderRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	base := t.base
	if base == nil {
		base = http.DefaultTransport
	}
	r := req.Clone(req.Context())
	for k, vs := range t.headers {
		for _, v := range vs {
			r.Header.Set(k, v)
		}
	}
	return base.RoundTrip(r)
}