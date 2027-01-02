package gateway

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/c18t/go-app-twitter-api/internal/usecase/port"
)

// toServer sends every request to a test server instead of X.
type toServer struct {
	host string
	urls []string
	// resendable is true when net/http could send the last request again.
	resendable bool
}

func (s *toServer) RoundTrip(req *http.Request) (*http.Response, error) {
	s.urls = append(s.urls, req.URL.String())
	s.resendable = req.GetBody != nil
	req = req.Clone(req.Context())
	req.URL.Scheme, req.URL.Host = "http", s.host
	return http.DefaultTransport.RoundTrip(req)
}

func newTestClient(t *testing.T, handler http.HandlerFunc) (*http.Client, *toServer) {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client, err := NewHTTPClient(nil)
	if err != nil {
		t.Fatal(err)
	}
	transport := &toServer{host: strings.TrimPrefix(server.URL, "http://")}
	client.Transport = transport
	return client, transport
}

func respond(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = fmt.Fprint(w, body)
	}
}

const tokenResponse = `{"token_type":"bearer","expires_in":7200,"access_token":"secret-access","refresh_token":"secret-refresh"}`

func assertNoSecret(t *testing.T, err error) {
	t.Helper()
	if strings.Contains(err.Error(), "secret") {
		t.Errorf("error leaks a secret: %v", err)
	}
}

func TestNewAuthorization(t *testing.T) {
	g := &oauthGateway{}
	a := g.NewAuthorization("client")
	u, err := url.Parse(a.URL)
	if err != nil {
		t.Fatal(err)
	}
	if got := u.Scheme + "://" + u.Host + u.Path; got != "https://x.com/i/oauth2/authorize" {
		t.Errorf("endpoint = %q", got)
	}
	sum := sha256.Sum256([]byte(a.Verifier))
	for name, want := range map[string]string{
		"response_type":         "code",
		"client_id":             "client",
		"redirect_uri":          "http://127.0.0.1:21670/callback",
		"scope":                 "tweet.read tweet.write users.read offline.access",
		"state":                 a.State,
		"code_challenge_method": "S256",
		"code_challenge":        base64.RawURLEncoding.EncodeToString(sum[:]),
	} {
		if got := u.Query().Get(name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	if strings.Contains(a.URL, a.Verifier) || strings.Contains(fmt.Sprintf("%v %+v %#v", a, *a, a), a.Verifier) {
		t.Error("the verifier is exposed")
	}
	if b := g.NewAuthorization("client"); a.State == b.State || a.Verifier == b.Verifier || a.State == a.Verifier {
		t.Error("state and verifier must differ on every attempt")
	}
}

func TestExchangeSendsPublicClientRequest(t *testing.T) {
	var form url.Values
	var authorization string
	client, transport := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		form, authorization = r.PostForm, r.Header.Get("Authorization")
		respond(http.StatusOK, tokenResponse)(w, r)
	})

	token, err := (&oauthGateway{client: client}).Exchange(context.Background(), "client", "the-code", "the-verifier")
	if err != nil {
		t.Fatal(err)
	}
	if token.AccessToken != "secret-access" || token.RefreshToken != "secret-refresh" {
		t.Error("the token differs from the response")
	}
	if left := time.Until(token.Expiry); left < 119*time.Minute || left > 2*time.Hour {
		t.Errorf("token expires in %s, want about 2h", left)
	}

	want := url.Values{
		"grant_type":    {"authorization_code"},
		"client_id":     {"client"},
		"code":          {"the-code"},
		"code_verifier": {"the-verifier"},
		"redirect_uri":  {"http://127.0.0.1:21670/callback"},
	}
	if form.Encode() != want.Encode() {
		t.Errorf("form = %v, want %v", form, want)
	}
	if authorization != "" {
		t.Error("a public client must not send an Authorization header")
	}
	if len(transport.urls) != 1 || transport.urls[0] != "https://api.x.com/2/oauth2/token" {
		t.Errorf("requests = %v", transport.urls)
	}
}

func TestExchangeRejectsUnusableResponse(t *testing.T) {
	for name, tt := range map[string]struct {
		status int
		body   string
	}{
		"no refresh token": {http.StatusOK, `{"access_token":"secret-access","expires_in":7200}`},
		"no expiry":        {http.StatusOK, `{"access_token":"secret-access","refresh_token":"secret-refresh"}`},
		"no access token":  {http.StatusOK, `{"refresh_token":"secret-refresh","expires_in":7200}`},
		"not JSON":         {http.StatusOK, `secret`},
		"rejected":         {http.StatusBadRequest, `{"error":"invalid_request","error_description":"secret"}`},
		"error not JSON":   {http.StatusBadGateway, `secret`},
		"redirect":         {http.StatusTemporaryRedirect, `secret`},
	} {
		t.Run(name, func(t *testing.T) {
			client, transport := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Location", "https://example.com/")
				respond(tt.status, tt.body)(w, r)
			})
			_, err := (&oauthGateway{client: client}).Exchange(context.Background(), "client", "secret-code", "secret-verifier")
			if err == nil {
				t.Fatal("Exchange() = nil error, want error")
			}
			assertNoSecret(t, err)
			if len(transport.urls) != 1 {
				t.Errorf("sent %d requests, want 1", len(transport.urls))
			}
		})
	}
}

func TestRefreshReturnsNewToken(t *testing.T) {
	var form url.Values
	client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		form = r.PostForm
		respond(http.StatusOK, tokenResponse)(w, r)
	})
	token, err := (&oauthGateway{client: client}).Refresh(context.Background(), "client", "old-refresh")
	if err != nil {
		t.Fatal(err)
	}
	if token.AccessToken != "secret-access" || token.RefreshToken != "secret-refresh" {
		t.Error("the token differs from the response")
	}
	want := url.Values{"grant_type": {"refresh_token"}, "client_id": {"client"}, "refresh_token": {"old-refresh"}}
	if form.Encode() != want.Encode() {
		t.Errorf("form = %v, want %v", form, want)
	}
}

func TestRefreshTellsExpiredTokenFromTemporaryFailure(t *testing.T) {
	for name, tt := range map[string]struct {
		status       int
		body         string
		authRequired bool
	}{
		"bad request":      {http.StatusBadRequest, `{"error":"invalid_request","error_description":"secret"}`, true},
		"unauthorized":     {http.StatusUnauthorized, `secret`, true},
		"no refresh token": {http.StatusOK, `{"access_token":"secret-access","expires_in":7200}`, true},
		"rate limit":       {http.StatusTooManyRequests, `{"title":"secret"}`, false},
		"server error":     {http.StatusServiceUnavailable, `secret`, false},
	} {
		t.Run(name, func(t *testing.T) {
			client, transport := newTestClient(t, respond(tt.status, tt.body))
			_, err := (&oauthGateway{client: client}).Refresh(context.Background(), "client", "secret-old")
			if err == nil {
				t.Fatal("Refresh() = nil error, want error")
			}
			if got := errors.Is(err, port.ErrAuthRequired); got != tt.authRequired {
				t.Errorf("auth required = %v, want %v: %v", got, tt.authRequired, err)
			}
			if tt.status != http.StatusOK && !strings.Contains(err.Error(), fmt.Sprint(tt.status)) {
				t.Errorf("error does not name HTTP %d: %v", tt.status, err)
			}
			assertNoSecret(t, err)
			if len(transport.urls) != 1 {
				t.Errorf("sent %d requests, want 1", len(transport.urls))
			}
		})
	}
}

type brokenTransport struct{}

func (brokenTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("connection refused")
}

func TestRefreshReportsConnectionError(t *testing.T) {
	g := &oauthGateway{client: &http.Client{Transport: brokenTransport{}}}
	_, err := g.Refresh(context.Background(), "client", "secret-old")
	if err == nil || !strings.Contains(err.Error(), "connection refused") || errors.Is(err, port.ErrAuthRequired) {
		t.Fatalf("Refresh() = %v, want a connection error", err)
	}
	assertNoSecret(t, err)
}
