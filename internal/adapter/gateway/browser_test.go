package gateway

import (
	"slices"
	"testing"
)

func TestBrowserCommandPassesURLAsOneArgument(t *testing.T) {
	const url = "https://x.com/i/oauth2/authorize?a=1&b=2"
	for goos, want := range map[string][]string{
		"darwin":  {"open", url},
		"linux":   {"xdg-open", url},
		"windows": {"rundll32", "url.dll,FileProtocolHandler", url},
	} {
		got, err := browserCommand(goos, url)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(got.Args, want) {
			t.Errorf("browserCommand(%q) = %q, want %q", goos, got.Args, want)
		}
	}
	if _, err := browserCommand("plan9", url); err == nil {
		t.Error("browserCommand(plan9) = nil error, want error")
	}
}
