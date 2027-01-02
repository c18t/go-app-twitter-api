package gateway

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

func startCallback(t *testing.T, timeout time.Duration) *callbackWaiter {
	t.Helper()
	g := &callbackGateway{addr: "127.0.0.1:0", timeout: timeout}
	w, err := g.Listen("right-state")
	if err != nil {
		t.Fatal(err)
	}
	waiter := w.(*callbackWaiter)
	t.Cleanup(func() { _ = waiter.server.Close() })
	return waiter
}

func get(t *testing.T, w *callbackWaiter, path string, query url.Values) (status int, body string) {
	t.Helper()
	res, err := http.Get("http://" + w.addr.String() + path + "?" + query.Encode())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	if path == callbackPath {
		for name, want := range map[string]string{
			"Content-Type":    "text/html; charset=utf-8",
			"Cache-Control":   "no-store",
			"Referrer-Policy": "no-referrer",
		} {
			if got := res.Header.Get(name); got != want {
				t.Errorf("%s = %q, want %q", name, got, want)
			}
		}
	}
	return res.StatusCode, string(data)
}

func TestCallbackReturnsCodeAfterInvalidRequests(t *testing.T) {
	w := startCallback(t, time.Minute)

	for name, tt := range map[string]struct {
		path  string
		query url.Values
		want  int
	}{
		"wrong state":   {callbackPath, url.Values{"state": {"wrong"}, "code": {"bad"}}, http.StatusBadRequest},
		"no state":      {callbackPath, url.Values{"code": {"bad"}}, http.StatusBadRequest},
		"wrong denial":  {callbackPath, url.Values{"state": {"wrong"}, "error": {"access_denied"}}, http.StatusBadRequest},
		"no code":       {callbackPath, url.Values{"state": {"right-state"}}, http.StatusBadRequest},
		"another path":  {"/favicon.ico", nil, http.StatusNotFound},
		"path below it": {callbackPath + "/x", url.Values{"state": {"right-state"}, "code": {"bad"}}, http.StatusNotFound},
		"double slash":  {"/" + callbackPath, url.Values{"state": {"right-state"}, "code": {"bad"}}, http.StatusNotFound},
		"dot segments":  {"/x/.." + callbackPath, url.Values{"state": {"right-state"}, "code": {"bad"}}, http.StatusNotFound},
	} {
		got, body := get(t, w, tt.path, tt.query)
		if got != tt.want {
			t.Errorf("%s: status = %d, want %d", name, got, tt.want)
		}
		if strings.Contains(body, "right-state") || strings.Contains(body, "bad") {
			t.Errorf("%s: the page holds a value from the request", name)
		}
	}

	status, body := get(t, w, callbackPath, url.Values{"state": {"right-state"}, "code": {"secret-code"}})
	if status != http.StatusOK || !strings.Contains(body, "Authorization received") {
		t.Errorf("status = %d, body = %q", status, body)
	}
	if strings.Contains(body, "secret-code") || strings.Contains(body, "right-state") {
		t.Error("the page holds a value from the request")
	}

	code, err := w.Wait(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if code != "secret-code" {
		t.Error("Wait() returned another code")
	}
	if conn, err := net.Dial("tcp", w.addr.String()); err == nil {
		_ = conn.Close()
		t.Error("the listener is still open after Wait()")
	}
}

func TestCallbackAcceptsOnlyGet(t *testing.T) {
	w := startCallback(t, time.Minute)
	query := url.Values{"state": {"right-state"}, "code": {"bad"}}
	res, err := http.Post("http://"+w.addr.String()+callbackPath+"?"+query.Encode(), "text/plain", nil)
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusMethodNotAllowed || len(w.result) != 0 {
		t.Errorf("status = %d, results = %d", res.StatusCode, len(w.result))
	}
}

func TestCallbackReportsDenial(t *testing.T) {
	w := startCallback(t, time.Minute)
	status, body := get(t, w, callbackPath, url.Values{"state": {"right-state"}, "error": {"<b>denied</b>"}})
	if status != http.StatusBadRequest || !strings.Contains(body, "not granted") {
		t.Errorf("status = %d, body = %q", status, body)
	}
	if strings.Contains(body, "denied</b>") {
		t.Error("the page holds a value from the request")
	}
	if _, err := w.Wait(context.Background()); err == nil || !strings.Contains(err.Error(), "not granted") {
		t.Errorf("Wait() = %v, want a denial", err)
	}
}

func TestCallbackTimesOut(t *testing.T) {
	w := startCallback(t, 10*time.Millisecond)
	if _, err := w.Wait(context.Background()); err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Errorf("Wait() = %v, want a timeout", err)
	}
}

func TestCallbackRejectsPortInUse(t *testing.T) {
	used, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = used.Close() }()

	g := &callbackGateway{addr: used.Addr().String(), timeout: time.Minute}
	if _, err := g.Listen("state"); err == nil || !strings.Contains(err.Error(), g.addr) {
		t.Errorf("Listen() = %v, want an error that names %s", err, g.addr)
	}
}

func TestCallbackURLIsFixed(t *testing.T) {
	g, err := NewCallbackGateway(nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := g.(*callbackGateway); got.addr != "127.0.0.1:21670" || got.timeout != 5*time.Minute {
		t.Errorf("gateway = %+v", got)
	}
	if callbackURL != "http://127.0.0.1:21670/callback" {
		t.Errorf("callbackURL = %q", callbackURL)
	}
}
