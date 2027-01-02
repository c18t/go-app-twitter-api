package inject

import (
	"errors"
	"io"
	"net/http"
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

type logPage struct {
	status int
	body   string
}

// logFixture stands in for X, the clock and the presenter. Every secret value
// contains "secret".
type logFixture struct {
	t *testing.T
	i *do.RootScope

	userStatus int
	pages      []logPage

	requests []string
	queries  []string
	bearer   string
	output   *port.LogListUseCaseOutputData
	err      error
}

func newLogFixture(t *testing.T, pages ...logPage) *logFixture {
	t.Helper()
	setupFiles(t, authConfig)
	f := &logFixture{t: t, i: AddLogProvider(), userStatus: http.StatusOK, pages: pages}
	now := time.Date(2027, 1, 5, 12, 0, 0, 0, time.FixedZone("JST", 9*60*60))
	do.OverrideValue[core.Clock](f.i, func() time.Time { return now })
	do.Override(f.i, func(do.Injector) (*http.Client, error) { return &http.Client{Transport: f}, nil })
	do.Override(f.i, func(do.Injector) (presenter.LogListPresenter, error) { return f, nil })
	return f
}

func (f *logFixture) repo() port.TokenRepository {
	return do.MustInvoke[port.TokenRepository](f.i)
}

func (f *logFixture) saveToken(left time.Duration, userID string) {
	f.t.Helper()
	err := f.repo().Save(&port.Token{
		AccessToken: "secret-old-access", RefreshToken: "secret-old-refresh", Expiry: time.Now().Add(left), UserID: userID,
	})
	if err != nil {
		f.t.Fatal(err)
	}
}

// run returns the error of the command, wherever it was reported.
func (f *logFixture) run(args ...string) error {
	f.t.Helper()
	c, err := do.Invoke[controller.LogController](f.i)
	if err != nil {
		f.t.Fatal(err)
	}
	if err := core.InitConfig(""); err != nil {
		f.t.Fatal(err)
	}
	cmd := &cobra.Command{}
	cmd.Flags().StringVar(&c.Params().Since, controller.LogSinceFlag, "", "")
	cmd.Flags().StringVar(&c.Params().Until, controller.LogUntilFlag, "", "")
	cmd.Flags().BoolVar(&c.Params().JSON, "json", false, "")
	if err := cmd.ParseFlags(args); err != nil {
		f.t.Fatal(err)
	}
	f.output, f.err = nil, nil
	err = errors.Join(c.Exec(cmd, cmd.Flags().Args()), f.err)
	if err != nil && strings.Contains(err.Error(), "secret") {
		f.t.Errorf("error leaks a secret: %v", err)
	}
	if err != nil && f.output != nil {
		f.t.Error("a failure has an output")
	}
	return err
}

func (f *logFixture) RoundTrip(req *http.Request) (*http.Response, error) {
	page := logPage{http.StatusOK, ""}
	switch req.URL.Path {
	case "/2/oauth2/token":
		f.requests = append(f.requests, "refresh")
		page.body = `{"expires_in":7200,"access_token":"secret-new-access","refresh_token":"secret-new-refresh"}`
	case "/2/users/me":
		f.requests = append(f.requests, "user")
		page = logPage{f.userStatus, `{"data":{"id":"7"}}`}
	case "/2/users/7/tweets":
		f.requests = append(f.requests, "page")
		f.queries = append(f.queries, req.URL.Query().Get("pagination_token"))
		f.bearer = req.Header.Get("Authorization")
		if len(f.queries) > len(f.pages) {
			f.t.Fatal("too many pages were requested")
		}
		page = f.pages[len(f.queries)-1]
	default:
		f.t.Errorf("unexpected request to %s", req.URL)
	}
	return &http.Response{
		StatusCode: page.status,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(strings.NewReader(page.body)),
		Request:    req,
	}, nil
}

func (f *logFixture) Complete(output *port.LogListUseCaseOutputData) { f.output = output }
func (f *logFixture) Suspend(err error)                              { f.err = err }

func (f *logFixture) assertRequests(want ...string) {
	f.t.Helper()
	if !slices.Equal(f.requests, want) {
		f.t.Errorf("requests = %v, want %v", f.requests, want)
	}
}

const (
	newerPosts = `{"data":[{"id":"4","text":"d","created_at":"2027-01-02T04:00:00Z"},{"id":"3","text":"c","created_at":"2027-01-02T03:00:00Z"}],"meta":{"next_token":"p2"}}`
	emptyPage  = `{"meta":{"result_count":0,"next_token":"p3"}}`
	olderPosts = `{"data":[{"id":"2","text":"b","created_at":"2027-01-02T02:00:00Z"},{"id":"1","text":"a","created_at":"2027-01-02T01:00:00Z"}],"meta":{}}`
	noPosts    = `{"meta":{"result_count":0}}`
)

func TestLogReadsAllPagesOldestFirst(t *testing.T) {
	f := newLogFixture(t, logPage{200, newerPosts}, logPage{200, emptyPage}, logPage{200, olderPosts})
	f.saveToken(time.Hour, "7")
	if err := f.run("--json", "2027-01-02"); err != nil {
		t.Fatal(err)
	}
	f.assertRequests("page", "page", "page")
	if want := []string{"", "p2", "p3"}; !slices.Equal(f.queries, want) {
		t.Errorf("page tokens = %v, want %v", f.queries, want)
	}
	var ids []string
	for _, post := range f.output.Posts {
		ids = append(ids, post.ID)
	}
	if want := []string{"1", "2", "3", "4"}; !slices.Equal(ids, want) {
		t.Errorf("posts = %v, want %v", ids, want)
	}
	var bodies []string
	for _, response := range f.output.Responses {
		bodies = append(bodies, string(response))
	}
	if want := []string{newerPosts, emptyPage, olderPosts}; !slices.Equal(bodies, want) {
		t.Errorf("responses = %v, want them unchanged", bodies)
	}
	if !f.output.JSON || f.output.Range.ByDay || f.output.Range.Since != "2027-01-02" {
		t.Errorf("output = %+v", f.output)
	}
}

func TestLogReadsRange(t *testing.T) {
	f := newLogFixture(t, logPage{200, noPosts})
	f.saveToken(time.Hour, "7")
	if err := f.run("--since", "2027-01-01", "--until", "2027-01-03"); err != nil {
		t.Fatal(err)
	}
	if r := f.output.Range; !r.ByDay || r.Since != "2027-01-01" || r.Until != "2027-01-03" || f.output.JSON {
		t.Errorf("output = %+v", f.output)
	}
}

func TestLogSavesUserIDOnce(t *testing.T) {
	f := newLogFixture(t, logPage{200, noPosts}, logPage{200, noPosts})
	f.saveToken(time.Hour, "")
	for range 2 {
		if err := f.run("2027-01-02"); err != nil {
			t.Fatal(err)
		}
	}
	f.assertRequests("user", "page", "page")
	token, err := f.repo().Load()
	if err != nil {
		t.Fatal(err)
	}
	if token.UserID != "7" || token.AccessToken != "secret-old-access" || token.RefreshToken != "secret-old-refresh" {
		t.Errorf("user ID = %q, or the token changed", token.UserID)
	}
}

func TestLogRefreshesExpiredToken(t *testing.T) {
	f := newLogFixture(t, logPage{200, noPosts})
	f.saveToken(-time.Hour, "")
	if err := f.run("2027-01-02"); err != nil {
		t.Fatal(err)
	}
	f.assertRequests("refresh", "user", "page")
	token, err := f.repo().Load()
	if err != nil {
		t.Fatal(err)
	}
	if token.UserID != "7" || token.RefreshToken != "secret-new-refresh" || f.bearer != "Bearer secret-new-access" {
		t.Errorf("user ID = %q, or the refreshed token is not used", token.UserID)
	}
}

func TestLogStopsWhenUserIDIsNotSaved(t *testing.T) {
	f := newLogFixture(t)
	f.saveToken(time.Hour, "")
	repo := f.repo()
	do.Override(f.i, func(do.Injector) (port.TokenRepository, error) { return failingSave{repo}, nil })
	if err := f.run("2027-01-02"); err == nil || !strings.Contains(err.Error(), "save the user ID: disk full") {
		t.Errorf("err = %v", err)
	}
	f.assertRequests("user")
}

func TestLogFailsWithoutPartialResult(t *testing.T) {
	first := logPage{200, newerPosts}
	for name, tt := range map[string]struct {
		pages        []logPage
		message      string
		authRequired bool
	}{
		"second page fails":     {[]logPage{first, {503, `{"title":"Busy"}`}}, "HTTP 503 from X: Busy", false},
		"second page is broken": {[]logPage{first, {200, `{"data":[{"id":"1"`}}, "unexpected response", false},
		"rejected":              {[]logPage{{401, `{}`}}, "HTTP 401", true},
		"same page again":       {[]logPage{first, first}, "same next page", false},
	} {
		t.Run(name, func(t *testing.T) {
			f := newLogFixture(t, tt.pages...)
			f.saveToken(time.Hour, "7")
			err := f.run("2027-01-02")
			if err == nil || !strings.Contains(err.Error(), tt.message) {
				t.Fatalf("err = %v, want %q", err, tt.message)
			}
			if errors.Is(err, port.ErrAuthRequired) != tt.authRequired {
				t.Errorf("err = %v, want auth required = %v", err, tt.authRequired)
			}
			if len(f.requests) != len(tt.pages) {
				t.Errorf("requests = %v, want %d without a retry", f.requests, len(tt.pages))
			}
		})
	}
}

func TestLogSendsNothingWhenItCannotStart(t *testing.T) {
	for name, tt := range map[string]struct {
		args    []string
		message string
	}{
		"no date":        {nil, "a date is required"},
		"wrong date":     {[]string{"2027/01/02"}, "YYYY-MM-DD"},
		"empty since":    {[]string{"--since", ""}, "YYYY-MM-DD"},
		"empty until":    {[]string{"--since", "2027-01-02", "--until", ""}, "YYYY-MM-DD"},
		"only until":     {[]string{"--until", "2027-01-02"}, "--since"},
		"date and range": {[]string{"2027-01-02", "--since", "2027-01-01"}, "not both"},
		"reversed":       {[]string{"--since", "2027-01-02", "--until", "2027-01-01"}, "before"},
		"future":         {[]string{"2027-01-06"}, "not started"},
		"no saved token": {[]string{"2027-01-02"}, "gatapi auth"},
	} {
		t.Run(name, func(t *testing.T) {
			f := newLogFixture(t)
			if name != "no saved token" {
				f.saveToken(time.Hour, "7")
			}
			if err := f.run(tt.args...); err == nil || !strings.Contains(err.Error(), tt.message) {
				t.Errorf("err = %v, want %q", err, tt.message)
			}
			f.assertRequests()
		})
	}
}
