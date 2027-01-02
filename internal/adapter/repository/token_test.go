package repository

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/c18t/go-app-twitter-api/internal/usecase/port"
)

func setup(t *testing.T) (repo *tokenRepository, path string) {
	t.Helper()
	home, data := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_DATA_HOME", data)
	return &tokenRepository{write: writeAndSync}, filepath.Join(data, "gatapi", "token.json")
}

func newToken(name string) *port.Token {
	return &port.Token{
		AccessToken:  name + "-access",
		RefreshToken: name + "-refresh",
		Expiry:       time.Date(2027, 1, 2, 3, 4, 5, 0, time.UTC),
	}
}

func assertLoads(t *testing.T, repo *tokenRepository, want *port.Token) {
	t.Helper()
	got, err := repo.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got.AccessToken != want.AccessToken || got.RefreshToken != want.RefreshToken || !got.Expiry.Equal(want.Expiry) ||
		got.UserID != want.UserID {
		t.Error("loaded token differs from the saved one")
	}
}

func assertOnlyTokenFile(t *testing.T, path string) {
	t.Helper()
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "token.json" {
		t.Errorf("data directory holds %v, want only token.json", entries)
	}
}

func TestSaveCreatesPrivateFile(t *testing.T) {
	repo, path := setup(t)
	if err := repo.Save(newToken("first")); err != nil {
		t.Fatal(err)
	}
	assertLoads(t, repo, newToken("first"))
	assertOnlyTokenFile(t, path)

	if runtime.GOOS == "windows" {
		return // Windows does not keep Unix permission bits.
	}
	for target, want := range map[string]os.FileMode{path: 0o600, filepath.Dir(path): 0o700} {
		info, err := os.Stat(target)
		if err != nil {
			t.Fatal(err)
		}
		if got := info.Mode().Perm(); got != want {
			t.Errorf("mode of %s = %o, want %o", target, got, want)
		}
	}
}

func TestSaveKeepsUserID(t *testing.T) {
	repo, path := setup(t)
	token := newToken("first")
	token.UserID = "1234567890123456789"
	if err := repo.Save(token); err != nil {
		t.Fatal(err)
	}
	assertLoads(t, repo, token)

	// Without an ID, the file is the same as the one of previous versions.
	if err := repo.Save(newToken("second")); err != nil {
		t.Fatal(err)
	}
	assertLoads(t, repo, newToken("second"))
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "user_id") {
		t.Error("the file has user_id although the ID is unknown")
	}
}

func TestSaveReplacesToken(t *testing.T) {
	repo, path := setup(t)
	for _, name := range []string{"first", "second"} {
		if err := repo.Save(newToken(name)); err != nil {
			t.Fatal(err)
		}
	}
	assertLoads(t, repo, newToken("second"))
	assertOnlyTokenFile(t, path)
}

func TestSaveKeepsPreviousTokenWhenWriteFails(t *testing.T) {
	repo, path := setup(t)
	if err := repo.Save(newToken("first")); err != nil {
		t.Fatal(err)
	}

	errWrite := errors.New("disk full")
	repo.write = func(f *os.File, data []byte) error {
		if _, err := f.Write(data[:len(data)/2]); err != nil {
			t.Fatal(err)
		}
		return errWrite
	}
	if err := repo.Save(newToken("second")); !errors.Is(err, errWrite) {
		t.Errorf("Save() = %v, want %v", err, errWrite)
	}
	assertLoads(t, repo, newToken("first"))
	assertOnlyTokenFile(t, path)
}

func TestLoadWithoutFile(t *testing.T) {
	repo, _ := setup(t)
	if _, err := repo.Load(); !errors.Is(err, port.ErrTokenNotFound) {
		t.Errorf("Load() = %v, want %v", err, port.ErrTokenNotFound)
	}
}

func TestLoadRejectsInvalidFile(t *testing.T) {
	for name, content := range map[string]string{
		"broken":           `{"access_token":"secret`,
		"empty":            ``,
		"no refresh token": `{"access_token":"secret","expiry":"2027-01-02T03:04:05Z"}`,
		"no access token":  `{"refresh_token":"secret","expiry":"2027-01-02T03:04:05Z"}`,
		"no expiry":        `{"access_token":"secret","refresh_token":"secret"}`,
		"wrong user ID":    `{"access_token":"secret","refresh_token":"secret","expiry":"2027-01-02T03:04:05Z","user_id":"1/../secret"}`,
	} {
		t.Run(name, func(t *testing.T) {
			repo, path := setup(t)
			if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
			_, err := repo.Load()
			if !errors.Is(err, port.ErrTokenInvalid) {
				t.Fatalf("Load() = %v, want %v", err, port.ErrTokenInvalid)
			}
			if !strings.Contains(err.Error(), path) || strings.Contains(err.Error(), "secret") {
				t.Errorf("error must name the file without its content: %v", err)
			}
		})
	}
}
