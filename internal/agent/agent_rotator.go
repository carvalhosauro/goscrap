package agent

import (
	"net/http"

	"github.com/corpix/uarand"
)

// Rotator is an http.RoundTripper that sets a random User-Agent on each request.
type Rotator struct {
	Next http.RoundTripper
}

// RoundTrip implements http.RoundTripper.
func (r *Rotator) RoundTrip(req *http.Request) (*http.Response, error) {
	req2 := req.Clone(req.Context())
	if req2.Header == nil {
		req2.Header = make(http.Header)
	}
	req2.Header.Set("User-Agent", uarand.GetRandom())
	base := r.Next
	if base == nil {
		base = http.DefaultTransport
	}
	return base.RoundTrip(req2)
}
