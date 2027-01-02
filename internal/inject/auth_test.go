package inject

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/c18t/go-app-twitter-api/internal/adapter/controller"
	"github.com/c18t/go-app-twitter-api/internal/adapter/presenter"
	"github.com/c18t/go-app-twitter-api/internal/core"
	"github.com/c18t/go-app-twitter-api/internal/usecase/port"
	"github.com/samber/do/v2"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// authFixture stands in for X, the browser and the callback port. Every secret
// value contains "secret".
type authFixture struct {
	t *testing.T
	i *do.RootScope

	tokenStatus int
	tokenBody   string
	listenErr   error
	waitErr     error
	browserErr  error

	events    []string
	state     string
	openedURL string
	verifier  string
	completed string
	warning   error
	err       error
}

// setupFiles points every path at a temporary directory and writes the config.
func setupFiles(t *testing.T, config string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, "data"))
	viper.Reset()
	t.Cleanup(viper.Reset)
	if config != "" {
		dir := filepath.Join(home, "config", "gatapi")
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "config.toml"), []byte(config), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func newAuthFixture(t *testing.T, config string) *authFixture {
	t.Helper()
	setupFiles(t, config)

	f := &authFixture{
		t:           t,
		i:           AddAuthProvider(),
		tokenStatus: http.StatusOK,
		tokenBody:   `{"expires_in":7200,"access_token":"secret-access","refresh_token":"secret-refresh"}`,
	}
	do.Override(f.i, func(do.Injector) (*http.Client, error) { return &http.Client{Transport: f}, nil })
	do.Override(f.i, func(do.Injector) (port.CallbackGateway, error) { return f, nil })
	do.Override(f.i, func(do.Injector) (port.Browser, error) { return f, nil })
	return f
}

// fakePresenter records the output instead of printing it.
func (f *authFixture) fakePresenter() *authFixture {
	do.Override(f.i, func(do.Injector) (presenter.AuthAuthorizePresenter, error) { return f, nil })
	return f
}

// run loads the config after the controller is created, as the command does.
func (f *authFixture) run() error {
	f.t.Helper()
	c, err := do.Invoke[controller.AuthController](f.i)
	if err != nil {
		f.t.Fatal(err)
	}
	if err := core.InitConfig(""); err != nil {
		f.t.Fatal(err)
	}
	return c.Exec(&cobra.Command{}, nil)
}

func (f *authFixture) tokenFile() string {
	f.t.Helper()
	data, err := os.ReadFile(filepath.Join(os.Getenv("XDG_DATA_HOME"), "gatapi", "token.json"))
	if errors.Is(err, os.ErrNotExist) {
		return ""
	}
	if err != nil {
		f.t.Fatal(err)
	}
	return string(data)
}

func (f *authFixture) RoundTrip(req *http.Request) (*http.Response, error) {
	f.events = append(f.events, "exchange")
	if err := req.ParseForm(); err != nil {
		f.t.Error(err)
	}
	if req.PostForm.Get("client_id") != "my-client" || req.PostForm.Get("code") != "secret-code" {
		f.t.Error("the token request has another client ID or code")
	}
	f.verifier = req.PostForm.Get("code_verifier")
	return &http.Response{
		StatusCode: f.tokenStatus,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(strings.NewReader(f.tokenBody)),
		Request:    req,
	}, nil
}

func (f *authFixture) Listen(state string) (port.CallbackWaiter, error) {
	f.events = append(f.events, "listen")
	f.state = state
	return f, f.listenErr
}

func (f *authFixture) Wait(context.Context) (string, error) {
	f.events = append(f.events, "wait")
	return "secret-code", f.waitErr
}

func (f *authFixture) Open(url string) error {
	f.events = append(f.events, "open")
	f.openedURL = url
	return f.browserErr
}

func (f *authFixture) ShowURL(string) { f.events = append(f.events, "show") }
func (f *authFixture) Warn(err error) { f.warning = err }
func (f *authFixture) Complete(output *port.AuthAuthorizeUseCaseOutputData) {
	f.completed = output.Message
}
func (f *authFixture) Suspend(err error) { f.err = err }

const authConfig = "client_id = 'my-client'\n"

func TestAuthSavesToken(t *testing.T) {
	f := newAuthFixture(t, authConfig).fakePresenter()
	if err := f.run(); err != nil {
		t.Fatal(err)
	}
	if f.err != nil || f.completed == "" {
		t.Fatalf("err = %v, completed = %q", f.err, f.completed)
	}
	if want := []string{"listen", "show", "open", "wait", "exchange"}; !slices.Equal(f.events, want) {
		t.Errorf("events = %v, want %v", f.events, want)
	}
	u, err := url.Parse(f.openedURL)
	if err != nil {
		t.Fatal(err)
	}
	if u.Query().Get("client_id") != "my-client" || u.Query().Get("state") != f.state {
		t.Error("the opened URL has another client ID or state")
	}
	if !strings.Contains(f.tokenFile(), "secret-refresh") {
		t.Error("the token is not saved")
	}

	// A second run replaces the token. It can authorize another user, so the
	// user ID must not remain.
	repo := do.MustInvoke[port.TokenRepository](f.i)
	token, err := repo.Load()
	if err != nil {
		t.Fatal(err)
	}
	if token.UserID != "" {
		t.Errorf("user ID = %s, want none", token.UserID)
	}
	token.UserID = "42"
	if err := repo.Save(token); err != nil {
		t.Fatal(err)
	}
	f.tokenBody = strings.ReplaceAll(f.tokenBody, "secret-", "secret-second-")
	if err := f.run(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(f.tokenFile(), "secret-second-refresh") {
		t.Error("the token is not replaced")
	}
	if strings.Contains(f.tokenFile(), "user_id") {
		t.Error("the ID of the previous user remains")
	}
}

func TestAuthRequiresClientID(t *testing.T) {
	for name, config := range map[string]string{
		"no file": "",
		"no key":  "other = 1\n",
		"blank":   "client_id = ' '\n",
	} {
		t.Run(name, func(t *testing.T) {
			f := newAuthFixture(t, config).fakePresenter()
			err := f.run()
			want := filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "gatapi", "config.toml")
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("err = %v, want an error that names %s", err, want)
			}
			if len(f.events) != 0 {
				t.Errorf("events = %v, want none", f.events)
			}
		})
	}
}

func TestAuthContinuesWithoutBrowser(t *testing.T) {
	f := newAuthFixture(t, authConfig).fakePresenter()
	f.browserErr = errors.New("no browser")
	if err := f.run(); err != nil {
		t.Fatal(err)
	}
	if !errors.Is(f.warning, f.browserErr) || f.err != nil || f.completed == "" {
		t.Errorf("warning = %v, err = %v, completed = %q", f.warning, f.err, f.completed)
	}
}

func TestAuthFailureKeepsSavedToken(t *testing.T) {
	for name, tt := range map[string]struct {
		set    func(f *authFixture)
		events []string
	}{
		"port in use": {
			func(f *authFixture) { f.listenErr = errors.New("in use") },
			[]string{"listen"},
		},
		"denied": {
			func(f *authFixture) { f.waitErr = errors.New("denied") },
			[]string{"listen", "show", "open", "wait"},
		},
		"rejected": {
			func(f *authFixture) { f.tokenStatus, f.tokenBody = http.StatusBadRequest, `{"detail":"secret"}` },
			[]string{"listen", "show", "open", "wait", "exchange"},
		},
		"no refresh token": {
			func(f *authFixture) { f.tokenBody = `{"expires_in":7200,"access_token":"secret-access"}` },
			[]string{"listen", "show", "open", "wait", "exchange"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			f := newAuthFixture(t, authConfig).fakePresenter()
			if err := f.run(); err != nil {
				t.Fatal(err)
			}
			saved := f.tokenFile()
			f.events, f.completed = nil, ""

			tt.set(f)
			if err := f.run(); err != nil {
				t.Fatal(err)
			}
			if f.err == nil || f.completed != "" {
				t.Fatalf("err = %v, completed = %q, want a failure", f.err, f.completed)
			}
			if strings.Contains(f.err.Error(), "secret") || (f.verifier != "" && strings.Contains(f.err.Error(), f.verifier)) {
				t.Errorf("error leaks a secret: %v", f.err)
			}
			if !slices.Equal(f.events, tt.events) {
				t.Errorf("events = %v, want %v", f.events, tt.events)
			}
			if f.tokenFile() != saved {
				t.Error("the saved token changed")
			}
		})
	}
}

func TestAuthReportsSaveFailure(t *testing.T) {
	f := newAuthFixture(t, authConfig).fakePresenter()
	// A file in place of the data directory makes saving fail.
	if err := os.WriteFile(os.Getenv("XDG_DATA_HOME"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := f.run(); err != nil {
		t.Fatal(err)
	}
	if f.err == nil || f.completed != "" {
		t.Fatalf("err = %v, completed = %q, want a failure", f.err, f.completed)
	}
	if strings.Contains(f.err.Error(), "secret") {
		t.Errorf("error leaks a secret: %v", f.err)
	}
}

func TestAuthOutputHidesSecrets(t *testing.T) {
	f := newAuthFixture(t, authConfig)
	f.browserErr = errors.New("no browser")

	file, err := os.Create(filepath.Join(t.TempDir(), "output"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = file.Close() }()
	stdout, stderr := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = file, file
	defer func() { os.Stdout, os.Stderr = stdout, stderr }()
	err = f.run()
	os.Stdout, os.Stderr = stdout, stderr
	if err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(file.Name())
	if err != nil {
		t.Fatal(err)
	}
	output := string(data)
	for _, want := range []string{f.openedURL, "no browser", "Authorized"} {
		if !strings.Contains(output, want) {
			t.Errorf("output does not contain %q", want)
		}
	}
	if strings.Contains(output, "secret") || strings.Contains(output, f.verifier) {
		t.Error("output leaks a secret")
	}
}
