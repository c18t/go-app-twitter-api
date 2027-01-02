package gateway

import (
	"net/http"
	"time"

	"github.com/samber/do/v2"
)

// NewHTTPClient returns the client for X. It does not follow redirects, which
// could send a token to another host.
func NewHTTPClient(i do.Injector) (*http.Client, error) {
	return &http.Client{
		Timeout: 30 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}, nil
}
