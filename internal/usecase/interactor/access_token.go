package interactor

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/c18t/go-app-twitter-api/internal/usecase/port"
	"github.com/samber/do/v2"
)

// expiryMargin covers the time between the check and the use of the token.
const expiryMargin = 30 * time.Second

type accessTokenProvider struct {
	tokens port.TokenRepository `do:""`
	oauth  port.OAuthGateway    `do:""`
}

func NewAccessTokenProvider(i do.Injector) (port.AccessTokenProvider, error) {
	return &accessTokenProvider{
		tokens: do.MustInvoke[port.TokenRepository](i),
		oauth:  do.MustInvoke[port.OAuthGateway](i),
	}, nil
}

func (p *accessTokenProvider) AccessToken(ctx context.Context, clientID string) (string, error) {
	token, err := p.tokens.Load()
	if errors.Is(err, port.ErrTokenNotFound) || errors.Is(err, port.ErrTokenInvalid) {
		return "", fmt.Errorf("%w (%w)", port.ErrAuthRequired, err)
	}
	if err != nil {
		return "", err
	}
	if time.Until(token.Expiry) > expiryMargin {
		return token.AccessToken, nil
	}

	userID := token.UserID
	token, err = p.oauth.Refresh(ctx, clientID, token.RefreshToken)
	if err != nil {
		return "", err
	}
	// The refreshed token belongs to the same user.
	token.UserID = userID
	// Save before use: the previous refresh token no longer works.
	if err := p.tokens.Save(token); err != nil {
		return "", fmt.Errorf("%w (the refreshed token could not be saved: %w)", port.ErrAuthRequired, err)
	}
	return token.AccessToken, nil
}
