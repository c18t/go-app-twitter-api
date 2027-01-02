package presenter

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/c18t/go-app-twitter-api/internal/usecase/port"
)

// capture returns what f writes to stdout and stderr.
func capture(t *testing.T, f func()) (stdout, stderr string) {
	t.Helper()
	dir := t.TempDir()
	var files [2]*os.File
	for n := range files {
		file, err := os.Create(filepath.Join(dir, fmt.Sprint(n)))
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = file.Close() }()
		files[n] = file
	}
	func() {
		out, err := os.Stdout, os.Stderr
		defer func() { os.Stdout, os.Stderr = out, err }()
		os.Stdout, os.Stderr = files[0], files[1]
		f()
	}()
	var content [2]string
	for n, file := range files {
		data, err := os.ReadFile(file.Name())
		if err != nil {
			t.Fatal(err)
		}
		content[n] = string(data)
	}
	return content[0], content[1]
}

func TestTweetComplete(t *testing.T) {
	const url = "https://x.com/i/web/status/1"
	for name, tt := range map[string]struct {
		json                   bool
		response, stdout, errs string
	}{
		"URL":               {false, `{}`, url + "\n", "Posted.\n"},
		"JSON":              {true, `{"data": {"id":"1"}, "x":[1]}`, `{"data": {"id":"1"}, "x":[1]}` + "\n", ""},
		"JSON with newline": {true, "{}\n", "{}\n", ""},
	} {
		t.Run(name, func(t *testing.T) {
			p := &tweetPostPresenter{exit: func(code int) { t.Errorf("exit(%d) was called", code) }}
			stdout, stderr := capture(t, func() {
				p.Complete(&port.TweetPostUseCaseOutputData{URL: url, Response: []byte(tt.response), JSON: tt.json})
			})
			if stdout != tt.stdout || stderr != tt.errs {
				t.Errorf("stdout = %q, stderr = %q", stdout, stderr)
			}
		})
	}
}

func TestTweetSuspend(t *testing.T) {
	for name, tt := range map[string]struct {
		err  error
		want int
	}{
		"not posted":    {errors.New("rejected"), 1},
		"auth required": {fmt.Errorf("%w (HTTP 401)", port.ErrAuthRequired), 1},
		"unknown":       {fmt.Errorf("%w (timeout)", port.ErrPostUnknown), 3},
	} {
		t.Run(name, func(t *testing.T) {
			var codes []int
			p := &tweetPostPresenter{exit: func(code int) { codes = append(codes, code) }}
			stdout, stderr := capture(t, func() { p.Suspend(tt.err) })
			if len(codes) != 1 || codes[0] != tt.want {
				t.Errorf("exit codes = %v, want [%d]", codes, tt.want)
			}
			if stdout != "" || stderr != "Error: "+tt.err.Error()+"\n" {
				t.Errorf("stdout = %q, stderr = %q", stdout, stderr)
			}
		})
	}
}
