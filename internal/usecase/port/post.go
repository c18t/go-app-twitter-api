package port

import (
	"context"
	"errors"
)

// ErrPostUnknown means that the post may have been created although gatapi
// could not confirm it. Posting again can create a duplicate.
var ErrPostUnknown = errors.New("the post may have been created: check X before retrying")

// Post is a created post.
type Post struct {
	ID string
	// Response is the response body from X, unchanged.
	Response []byte
}

// PostGateway creates posts on X.
type PostGateway interface {
	// Create sends one request and never retries. The error wraps
	// ErrPostUnknown when the result is unclear, and ErrAuthRequired when X
	// rejects the access token.
	Create(ctx context.Context, accessToken, text string) (*Post, error)
}

// AccessTokenProvider returns a usable access token of the saved user.
type AccessTokenProvider interface {
	// AccessToken refreshes and saves the token when it has expired. The error
	// wraps ErrAuthRequired when the user has to authorize again.
	AccessToken(ctx context.Context, clientID string) (string, error)
}
