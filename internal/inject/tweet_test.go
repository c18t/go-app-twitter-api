package inject

import (
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/c18t/go-app-twitter-api/internal/adapter/controller"
	"github.com/c18t/go-app-twitter-api/internal/adapter/presenter"
	"github.com/c18t/go-app-twitter-api/internal/core"
	"github.com/c18t/go-app-twitter-api/internal/usecase/port"
	"github.com/samber/do/v2"
	"github.com/spf13/cobra"
)

// tweetFixture stands in for X and the presenter. Every secret value contains
// "secret".
type tweetFixture struct {
	t *testing.T
	i *do.RootScope

	tokenStatus int
	tokenBody   string
	postStatus  int
	onPost      func()

	requests []string
	bearer   string
	body     string
	output   *port.TweetPostUseCaseOutputData
	err      error
}

const postResponse = `{"data":{"id":"42","text":"hi"}}`

func newTweetFixture(t *testing.T) *tweetFixture {
	t.Helper()
	setupFiles(t, authConfig)
	f := &tweetFixture{
		t:           t,
		i:           AddTweetProvider(),
		tokenStatus: http.StatusOK,
		tokenBody:   `{"expires_in":7200,"access_token":"secret-new-access","refresh_token":"secret-new-refresh"}`,
		postStatus:  http.StatusCreated,
	}
	do.Override(f.i, func(do.Injector) (*http.Client, error) { return &http.Client{Transport: f}, nil })
	do.Override(f.i, func(do.Injector) (presenter.TweetPostPresenter, error) { return f, nil })
	return f
}

func (f *tweetFixture) saveToken(left time.Duration) {
	f.t.Helper()
	err := do.MustInvoke[port.TokenRepository](f.i).Save(&port.Token{
		AccessToken: "secret-old-access", RefreshToken: "secret-old-refresh", Expiry: time.Now().Add(left),
	})
	if err != nil {
		f.t.Fatal(err)
	}
}

func (f *tweetFixture) run(text string, json bool) {
	f.t.Helper()
	c, err := do.Invoke[controller.TweetController](f.i)
	if err != nil {
		f.t.Fatal(err)
	}
	c.Params().JSON = json
	if err := core.InitConfig(""); err != nil {
		f.t.Fatal(err)
	}
	if err := c.Exec(&cobra.Command{}, []string{text}); err != nil {
		f.t.Fatal(err)
	}
	if f.err != nil && strings.Contains(f.err.Error(), "secret") {
		f.t.Errorf("error leaks a secret: %v", f.err)
	}
}

func (f *tweetFixture) RoundTrip(req *http.Request) (*http.Response, error) {
	data, err := io.ReadAll(req.Body)
	if err != nil {
		f.t.Error(err)
	}
	status, body := f.tokenStatus, f.tokenBody
	switch req.URL.Path {
	case "/2/oauth2/token":
		f.requests = append(f.requests, "refresh")
		if !strings.Contains(string(data), "refresh_token=secret-old-refresh") {
			f.t.Error("the refresh request has another refresh token")
		}
	case "/2/tweets":
		f.requests = append(f.requests, "post")
		f.bearer, f.body = req.Header.Get("Authorization"), string(data)
		status, body = f.postStatus, postResponse
		if f.onPost != nil {
			f.onPost()
		}
	default:
		f.t.Errorf("unexpected request to %s", req.URL)
	}
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
		Request:    req,
	}, nil
}

func (f *tweetFixture) Complete(output *port.TweetPostUseCaseOutputData) { f.output = output }
func (f *tweetFixture) Suspend(err error)                                { f.err = err }

func TestTweetPosts(t *testing.T) {
	for name, json := range map[string]bool{"URL": false, "JSON": true} {
		t.Run(name, func(t *testing.T) {
			f := newTweetFixture(t)
			f.saveToken(time.Hour)
			f.run(" hi ", json)
			if f.err != nil {
				t.Fatal(f.err)
			}
			if !slices.Equal(f.requests, []string{"post"}) || f.bearer != "Bearer secret-old-access" {
				t.Errorf("requests = %v, or another access token was used", f.requests)
			}
			if f.body != `{"text":" hi "}` {
				t.Errorf("body = %s", f.body)
			}
			if f.output.URL != "https://x.com/i/web/status/42" || string(f.output.Response) != postResponse || f.output.JSON != json {
				t.Errorf("output = %+v", f.output)
			}
		})
	}
}

func TestTweetSavesRefreshedTokenBeforePosting(t *testing.T) {
	f := newTweetFixture(t)
	f.saveToken(-time.Hour)
	f.onPost = func() {
		saved, err := do.MustInvoke[port.TokenRepository](f.i).Load()
		if err != nil {
			t.Fatal(err)
		}
		if saved.AccessToken != "secret-new-access" || saved.RefreshToken != "secret-new-refresh" {
			t.Error("the refreshed token is not saved before the post")
		}
	}
	f.run("hi", false)
	if f.err != nil {
		t.Fatal(f.err)
	}
	if !slices.Equal(f.requests, []string{"refresh", "post"}) || f.bearer != "Bearer secret-new-access" {
		t.Errorf("requests = %v, or another access token was used", f.requests)
	}
}

func TestTweetStopsBeforePosting(t *testing.T) {
	for name, tt := range map[string]struct {
		prepare      func(f *tweetFixture)
		text         string
		requests     []string
		authRequired bool
	}{
		"empty":         {func(f *tweetFixture) { f.saveToken(time.Hour) }, "", nil, false},
		"blank":         {func(f *tweetFixture) { f.saveToken(time.Hour) }, " \n\t", nil, false},
		"invalid UTF-8": {func(f *tweetFixture) { f.saveToken(time.Hour) }, "a\xff", nil, false},
		"no token":      {func(f *tweetFixture) {}, "hi", nil, true},
		"broken token": {func(f *tweetFixture) {
			f.saveToken(time.Hour)
			if err := os.WriteFile(tokenPath(), []byte("secret"), 0o600); err != nil {
				f.t.Fatal(err)
			}
		}, "hi", nil, true},
		"expired refresh token": {func(f *tweetFixture) {
			f.saveToken(-time.Hour)
			f.tokenStatus, f.tokenBody = http.StatusBadRequest, `{"error":"invalid_request"}`
		}, "hi", []string{"refresh"}, true},
		"temporary failure": {func(f *tweetFixture) {
			f.saveToken(-time.Hour)
			f.tokenStatus = http.StatusServiceUnavailable
		}, "hi", []string{"refresh"}, false},
	} {
		t.Run(name, func(t *testing.T) {
			f := newTweetFixture(t)
			tt.prepare(f)
			f.run(tt.text, false)
			if f.err == nil || f.output != nil {
				t.Fatalf("err = %v, output = %v, want a failure", f.err, f.output)
			}
			if errors.Is(f.err, port.ErrAuthRequired) != tt.authRequired {
				t.Errorf("err = %v, want auth required = %v", f.err, tt.authRequired)
			}
			if !slices.Equal(f.requests, tt.requests) {
				t.Errorf("requests = %v, want %v", f.requests, tt.requests)
			}
		})
	}
}

// failingSave loads from the real repository but cannot save.
type failingSave struct{ port.TokenRepository }

func (failingSave) Save(*port.Token) error { return errors.New("disk full") }

func TestTweetDoesNotPostWhenTokenIsNotSaved(t *testing.T) {
	f := newTweetFixture(t)
	f.saveToken(-time.Hour)
	repo := do.MustInvoke[port.TokenRepository](f.i)
	do.Override(f.i, func(do.Injector) (port.TokenRepository, error) { return failingSave{repo}, nil })

	f.run("hi", false)
	if !errors.Is(f.err, port.ErrAuthRequired) || !strings.Contains(f.err.Error(), "disk full") {
		t.Errorf("err = %v", f.err)
	}
	if !slices.Equal(f.requests, []string{"refresh"}) {
		t.Errorf("requests = %v, want only the refresh", f.requests)
	}
}

func TestTweetReportsRejection(t *testing.T) {
	f := newTweetFixture(t)
	f.saveToken(time.Hour)
	f.postStatus = http.StatusUnauthorized
	f.run("hi", false)
	if !errors.Is(f.err, port.ErrAuthRequired) || f.output != nil {
		t.Errorf("err = %v, output = %v", f.err, f.output)
	}
	if !slices.Equal(f.requests, []string{"post"}) {
		t.Errorf("requests = %v, want one post", f.requests)
	}
}

func tokenPath() string {
	return filepath.Join(os.Getenv("XDG_DATA_HOME"), "gatapi", "token.json")
}
