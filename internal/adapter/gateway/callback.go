package gateway

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/c18t/go-app-twitter-api/internal/usecase/port"
	"github.com/samber/do/v2"
)

const (
	callbackAddr = "127.0.0.1:21670"
	callbackPath = "/callback"
	// callbackURL must match the URL registered in the Developer Console.
	callbackURL = "http://" + callbackAddr + callbackPath

	callbackTimeout = 5 * time.Minute
	shutdownTimeout = 2 * time.Second
)

// The pages are fixed so that no value from the request reaches the browser.
const (
	pageHead = `<!DOCTYPE html>
<html lang="en">
<head><meta charset="utf-8"><title>gatapi</title></head>
<body>
`
	pageTail = `
</body>
</html>
`
	receivedPage = pageHead + `<h1>Authorization received</h1>
<p>Return to the terminal to see the result. You can close this page.</p>` + pageTail
	deniedPage = pageHead + `<h1>Authorization was not granted</h1>
<p>Return to the terminal. You can close this page.</p>` + pageTail
	invalidPage = pageHead + `<h1>Invalid request</h1>
<p>Run "gatapi auth" and use the page that it opens.</p>` + pageTail
)

type callbackGateway struct {
	addr    string
	timeout time.Duration
}

func NewCallbackGateway(i do.Injector) (port.CallbackGateway, error) {
	return &callbackGateway{addr: callbackAddr, timeout: callbackTimeout}, nil
}

type callbackResult struct {
	code string
	err  error
}

type callbackWaiter struct {
	state   string
	timeout time.Duration
	addr    net.Addr
	server  *http.Server
	result  chan callbackResult
}

func (g *callbackGateway) Listen(state string) (port.CallbackWaiter, error) {
	listener, err := net.Listen("tcp", g.addr)
	if err != nil {
		return nil, fmt.Errorf("listen for the callback (stop the process that uses %s): %w", g.addr, err)
	}

	w := &callbackWaiter{
		state:   state,
		timeout: g.timeout,
		addr:    listener.Addr(),
		result:  make(chan callbackResult, 1),
	}
	w.server = &http.Server{Handler: http.HandlerFunc(w.handle), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		if err := w.server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
			w.finish(callbackResult{err: fmt.Errorf("receive the callback: %w", err)})
		}
	}()
	return w, nil
}

func (w *callbackWaiter) Wait(ctx context.Context) (string, error) {
	// Shutdown lets the browser receive the whole page before gatapi exits.
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		if w.server.Shutdown(ctx) != nil {
			_ = w.server.Close()
		}
	}()

	timer := time.NewTimer(w.timeout)
	defer timer.Stop()
	select {
	case result := <-w.result:
		return result.code, result.err
	case <-timer.C:
		return "", fmt.Errorf("authorization timed out after %s: run \"gatapi auth\" again", w.timeout)
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func (w *callbackWaiter) handle(res http.ResponseWriter, req *http.Request) {
	// http.ServeMux would redirect a path such as "//callback" to a page that
	// holds the query.
	if req.URL.Path != callbackPath {
		http.NotFound(res, req)
		return
	}
	if req.Method != http.MethodGet {
		res.Header().Set("Allow", http.MethodGet)
		http.Error(res, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	query := req.URL.Query()
	code, denied := query.Get("code"), query.Get("error")

	// A request with a wrong state does not end the wait. Otherwise any page
	// could abort the authorization.
	if subtle.ConstantTimeCompare([]byte(query.Get("state")), []byte(w.state)) != 1 {
		writePage(res, http.StatusBadRequest, invalidPage)
		return
	}
	switch {
	case denied != "":
		writePage(res, http.StatusBadRequest, deniedPage)
		w.finish(callbackResult{err: fmt.Errorf("authorization was not granted: %q", denied)})
	case code != "":
		writePage(res, http.StatusOK, receivedPage)
		w.finish(callbackResult{code: code})
	default:
		writePage(res, http.StatusBadRequest, invalidPage)
	}
}

// finish keeps the first result only.
func (w *callbackWaiter) finish(result callbackResult) {
	select {
	case w.result <- result:
	default:
	}
}

func writePage(res http.ResponseWriter, status int, page string) {
	header := res.Header()
	header.Set("Content-Type", "text/html; charset=utf-8")
	header.Set("Cache-Control", "no-store")
	// The URL of the page holds the authorization code.
	header.Set("Referrer-Policy", "no-referrer")
	res.WriteHeader(status)
	_, _ = res.Write([]byte(page))
}
