package gateway

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"github.com/c18t/go-app-twitter-api/internal/usecase/port"
	"github.com/samber/do/v2"
	"golang.org/x/oauth2"
)

const (
	authorizeURL = "https://x.com/i/oauth2/authorize"
	tokenURL     = "https://api.x.com/2/oauth2/token"
)

type oauthGateway struct {
	client *http.Client `do:""`
}

func NewOAuthGateway(i do.Injector) (port.OAuthGateway, error) {
	return &oauthGateway{client: do.MustInvoke[*http.Client](i)}, nil
}

// config describes a public client, which has no client secret.
func (g *oauthGateway) config(clientID string) *oauth2.Config {
	return &oauth2.Config{
		ClientID: clientID,
		Endpoint: oauth2.Endpoint{
			AuthURL:  authorizeURL,
			TokenURL: tokenURL,
			// Detecting the style can send a single-use code or token twice.
			AuthStyle: oauth2.AuthStyleInParams,
		},
		RedirectURL: callbackURL,
		Scopes:      []string{"tweet.read", "tweet.write", "users.read", "offline.access"},
	}
}

func (g *oauthGateway) NewAuthorization(clientID string) *port.Authorization {
	// GenerateVerifier returns 32 random octets, which suit the state as well.
	state, verifier := oauth2.GenerateVerifier(), oauth2.GenerateVerifier()
	return &port.Authorization{
		URL:      g.config(clientID).AuthCodeURL(state, oauth2.S256ChallengeOption(verifier)),
		State:    state,
		Verifier: verifier,
	}
}

func (g *oauthGateway) Exchange(ctx context.Context, clientID, code, verifier string) (*port.Token, error) {
	token, err := g.config(clientID).Exchange(g.withClient(ctx), code, oauth2.VerifierOption(verifier))
	if err != nil {
		return nil, fmt.Errorf("get token: %w", sanitizeTokenError(err))
	}
	result, err := convertToken(token)
	if err != nil {
		return nil, fmt.Errorf("get token: %w", err)
	}
	return result, nil
}

func (g *oauthGateway) Refresh(ctx context.Context, clientID, refreshToken string) (*port.Token, error) {
	source := g.config(clientID).TokenSource(g.withClient(ctx), &oauth2.Token{RefreshToken: refreshToken})
	token, err := source.Token()
	if err != nil {
		var rejected *oauth2.RetrieveError
		if errors.As(err, &rejected) {
			switch rejected.Response.StatusCode {
			case http.StatusBadRequest, http.StatusUnauthorized:
				return nil, fmt.Errorf("%w (refresh token rejected: %w)", port.ErrAuthRequired, sanitizeTokenError(err))
			}
		}
		return nil, fmt.Errorf("refresh token: %w", sanitizeTokenError(err))
	}
	result, err := convertToken(token)
	if err != nil {
		// X has already invalidated refreshToken.
		return nil, fmt.Errorf("%w (refresh token: %w)", port.ErrAuthRequired, err)
	}
	return result, nil
}

func (g *oauthGateway) withClient(ctx context.Context) context.Context {
	return context.WithValue(ctx, oauth2.HTTPClient, g.client)
}

func convertToken(token *oauth2.Token) (*port.Token, error) {
	// oauth2 fills in the previous refresh token when the response has none, so
	// look at the response itself.
	refreshToken, _ := token.Extra("refresh_token").(string)
	if refreshToken == "" {
		return nil, errors.New("the response from X has no refresh token")
	}
	if token.Expiry.IsZero() {
		return nil, errors.New("the response from X has no expiry")
	}
	return &port.Token{
		AccessToken:  token.AccessToken,
		RefreshToken: refreshToken,
		Expiry:       token.Expiry,
	}, nil
}

// sanitizeTokenError drops the response body, which oauth2 puts in its errors.
func sanitizeTokenError(err error) error {
	var rejected *oauth2.RetrieveError
	if errors.As(err, &rejected) {
		if rejected.ErrorCode != "" {
			return fmt.Errorf("HTTP %d from X: %q", rejected.Response.StatusCode, rejected.ErrorCode)
		}
		return fmt.Errorf("HTTP %d from X", rejected.Response.StatusCode)
	}
	var transport *url.Error
	if errors.As(err, &transport) {
		return transport
	}
	return errors.New("unexpected response from X")
}
