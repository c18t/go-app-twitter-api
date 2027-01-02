package port

import (
	"context"
	"errors"
)

// ErrAuthRequired means that the user has to run `gatapi auth` again.
var ErrAuthRequired = errors.New(`authorization is required: run "gatapi auth"`)

// Authorization is one attempt to get the user's consent.
type Authorization struct {
	// URL is the page where the user grants access. It holds no secret.
	URL string
	// State identifies the callback that belongs to this attempt.
	State string
	// Verifier is the PKCE code verifier. It is secret.
	Verifier string
}

// String hides the verifier from %v, %+v and %s.
func (Authorization) String() string { return "Authorization{REDACTED}" }

// GoString hides the verifier from %#v.
func (Authorization) GoString() string { return "port.Authorization{REDACTED}" }

// OAuthGateway talks to the authorization server of X.
type OAuthGateway interface {
	NewAuthorization(clientID string) *Authorization
	// Exchange trades the authorization code for a token.
	Exchange(ctx context.Context, clientID, code, verifier string) (*Token, error)
	// Refresh returns a new token and makes refreshToken unusable. The error
	// wraps ErrAuthRequired when X no longer accepts refreshToken.
	Refresh(ctx context.Context, clientID, refreshToken string) (*Token, error)
}

// CallbackGateway receives the redirect from X after the user's decision.
type CallbackGateway interface {
	// Listen starts accepting the callback that carries state.
	Listen(state string) (CallbackWaiter, error)
}

// CallbackWaiter is a started listener.
type CallbackWaiter interface {
	// Wait returns the authorization code and stops the listener.
	Wait(ctx context.Context) (code string, err error)
}

// Browser opens a page in the user's default browser.
type Browser interface {
	Open(url string) error
}
