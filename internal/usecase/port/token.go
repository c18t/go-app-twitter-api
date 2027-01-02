package port

import (
	"errors"
	"regexp"
	"time"
)

var idPattern = regexp.MustCompile(`^[0-9]{1,19}$`)

// ValidID reports whether id has the form of an ID that X gives to users and
// posts. Check an ID before putting it in a URL.
func ValidID(id string) bool { return idPattern.MatchString(id) }

var (
	// ErrTokenNotFound means that no token has been saved yet.
	ErrTokenNotFound = errors.New("no saved token")
	// ErrTokenInvalid means that the saved token cannot be used as it is.
	ErrTokenInvalid = errors.New("saved token is invalid")
)

// Token is the OAuth 2.0 token pair of the authorized user.
type Token struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	Expiry       time.Time `json:"expiry"`
	// UserID is the ID of the authorized user. It is empty until a command
	// needs it, because reading it from X is billed.
	UserID string `json:"user_id,omitempty"`
}

// String hides the secrets from %v, %+v and %s.
func (Token) String() string { return "Token{REDACTED}" }

// GoString hides the secrets from %#v.
func (Token) GoString() string { return "port.Token{REDACTED}" }

// TokenRepository keeps the token between runs.
type TokenRepository interface {
	// Load returns ErrTokenNotFound or ErrTokenInvalid, possibly wrapped, when
	// the user has to authorize again.
	Load() (*Token, error)
	// Save replaces the saved token. When it fails, the previous one is kept.
	Save(token *Token) error
}
