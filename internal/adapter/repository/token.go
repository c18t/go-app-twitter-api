package repository

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/c18t/go-app-twitter-api/internal/core"
	"github.com/c18t/go-app-twitter-api/internal/usecase/port"
	"github.com/samber/do/v2"
)

const tokenFileName = "token.json"

type tokenRepository struct {
	// write is replaced in tests to fail halfway.
	write func(f *os.File, data []byte) error
}

func NewTokenRepository(i do.Injector) (port.TokenRepository, error) {
	return &tokenRepository{write: writeAndSync}, nil
}

func (r *tokenRepository) Load() (*port.Token, error) {
	path, err := tokenPath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, port.ErrTokenNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("read token file: %w", err)
	}

	var token port.Token
	// The cause is left out because it can quote the content of the file.
	if json.Unmarshal(data, &token) != nil ||
		token.AccessToken == "" || token.RefreshToken == "" || token.Expiry.IsZero() ||
		(token.UserID != "" && !port.ValidID(token.UserID)) {
		return nil, fmt.Errorf("%w: %s", port.ErrTokenInvalid, path)
	}
	return &token, nil
}

// Save writes a temporary file next to the token file and renames it, so that
// the token file always holds a complete token.
func (r *tokenRepository) Save(token *port.Token) (err error) {
	path, err := tokenPath()
	if err != nil {
		return err
	}
	data, err := json.Marshal(token)
	if err != nil {
		return fmt.Errorf("encode token: %w", err)
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create data directory: %w", err)
	}
	// os.CreateTemp creates the file with mode 0600.
	tmp, err := os.CreateTemp(dir, tokenFileName+".*.tmp")
	if err != nil {
		return fmt.Errorf("create temporary token file: %w", err)
	}
	defer func() {
		if err != nil {
			_ = os.Remove(tmp.Name())
		}
	}()

	if err := errors.Join(r.write(tmp, data), tmp.Close()); err != nil {
		return fmt.Errorf("write token file: %w", err)
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return fmt.Errorf("replace token file: %w", err)
	}
	return nil
}

func writeAndSync(f *os.File, data []byte) error {
	if _, err := f.Write(data); err != nil {
		return err
	}
	return f.Sync()
}

func tokenPath() (string, error) {
	dir, err := core.DataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, tokenFileName), nil
}
