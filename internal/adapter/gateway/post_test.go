package gateway

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/c18t/go-app-twitter-api/internal/usecase/port"
)

func TestCreatePostSendsTextOnly(t *testing.T) {
	const response = `{"data":{"id":"1234567890123456789","text":"hi","new_field":[1]},"other":true}`
	var method, body, authorization, contentType string
	client, transport := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		data, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		method, body = r.Method, string(data)
		authorization, contentType = r.Header.Get("Authorization"), r.Header.Get("Content-Type")
		respond(http.StatusCreated, response)(w, r)
	})

	post, err := (&postGateway{client: client}).Create(context.Background(), "the-token", "こんにちは \"X\"\n2 行目")
	if err != nil {
		t.Fatal(err)
	}
	if post.ID != "1234567890123456789" || string(post.Response) != response {
		t.Errorf("post = %s, response = %s", post.ID, post.Response)
	}
	if method != http.MethodPost || contentType != "application/json" || authorization != "Bearer the-token" {
		t.Errorf("method = %s, content type = %s", method, contentType)
	}
	if want := `{"text":"こんにちは \"X\"\n2 行目"}`; body != want {
		t.Errorf("body = %s, want %s", body, want)
	}
	if len(transport.urls) != 1 || transport.urls[0] != "https://api.x.com/2/tweets" {
		t.Errorf("requests = %v", transport.urls)
	}
	if transport.resendable {
		t.Error("net/http could send the post again")
	}
}

func TestCreatePostClassifiesFailure(t *testing.T) {
	const problem = `{"title":"The title","detail":"The detail","token":"secret"}`
	for name, tt := range map[string]struct {
		status  int
		body    string
		kind    error // nil when nothing was posted
		message string
	}{
		"created without ID":  {http.StatusCreated, `{"data":{"text":"secret"}}`, port.ErrPostUnknown, "HTTP 201"},
		"created, wrong ID":   {http.StatusCreated, `{"data":{"id":"1/../secret"}}`, port.ErrPostUnknown, "HTTP 201"},
		"created, not JSON":   {http.StatusCreated, `secret`, port.ErrPostUnknown, "HTTP 201"},
		"redirect":            {http.StatusTemporaryRedirect, ``, port.ErrPostUnknown, "HTTP 307"},
		"bad request":         {http.StatusBadRequest, `{"code":1,"message":"The message"}`, nil, "HTTP 400 from X: The message"},
		"unauthorized":        {http.StatusUnauthorized, problem, port.ErrAuthRequired, "HTTP 401"},
		"payment required":    {http.StatusPaymentRequired, problem, nil, "credits are insufficient"},
		"forbidden":           {http.StatusForbidden, problem, nil, "HTTP 403 from X: The title: The detail"},
		"forbidden, not JSON": {http.StatusForbidden, `<p>secret</p>`, nil, "HTTP 403 from X"},
		"rate limit":          {http.StatusTooManyRequests, problem, nil, "HTTP 429 from X: The title: The detail"},
		"server error":        {http.StatusInternalServerError, problem, port.ErrPostUnknown, "HTTP 500 from X: The title"},
		"unavailable":         {http.StatusServiceUnavailable, ``, port.ErrPostUnknown, "HTTP 503"},
	} {
		t.Run(name, func(t *testing.T) {
			client, transport := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Location", "https://example.com/")
				respond(tt.status, tt.body)(w, r)
			})
			_, err := (&postGateway{client: client}).Create(context.Background(), "secret-access", "hi")
			if err == nil || !strings.Contains(err.Error(), tt.message) {
				t.Fatalf("err = %v, want %q", err, tt.message)
			}
			for _, kind := range []error{port.ErrPostUnknown, port.ErrAuthRequired} {
				if got, want := errors.Is(err, kind), tt.kind == kind; got != want {
					t.Errorf("errors.Is(%v) = %v, want %v", kind, got, want)
				}
			}
			assertNoSecret(t, err)
			if len(transport.urls) != 1 {
				t.Errorf("sent %d requests, want 1", len(transport.urls))
			}
		})
	}
}

func TestCreatePostBeforeConnectionIsNotPosted(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	transport := &toServer{host: strings.TrimPrefix(server.URL, "http://")}
	server.Close()

	g := &postGateway{client: &http.Client{Transport: transport}}
	_, err := g.Create(context.Background(), "secret-access", "hi")
	if err == nil || errors.Is(err, port.ErrPostUnknown) {
		t.Fatalf("err = %v, want a connection error", err)
	}
	assertNoSecret(t, err)
}

func TestCreatePostAfterConnectionIsUnknown(t *testing.T) {
	release := make(chan struct{})
	for name, handler := range map[string]http.HandlerFunc{
		"timeout": func(http.ResponseWriter, *http.Request) { <-release },
		"closed":  func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) },
		"truncated": func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Length", "1000")
			respond(http.StatusCreated, `{"data":{"id":"1"}}`)(w, r)
		},
	} {
		t.Run(name, func(t *testing.T) {
			client, transport := newTestClient(t, handler)
			client.Timeout = 200 * time.Millisecond
			if name == "timeout" {
				// Runs before the server closes, which waits for the handler.
				t.Cleanup(func() { close(release) })
			}
			_, err := (&postGateway{client: client}).Create(context.Background(), "secret-access", "hi")
			if !errors.Is(err, port.ErrPostUnknown) {
				t.Fatalf("err = %v, want %v", err, port.ErrPostUnknown)
			}
			assertNoSecret(t, err)
			if len(transport.urls) != 1 {
				t.Errorf("sent %d requests, want 1", len(transport.urls))
			}
		})
	}
}
