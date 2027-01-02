package gateway

import (
	"fmt"
	"os/exec"
	"runtime"

	"github.com/c18t/go-app-twitter-api/internal/usecase/port"
	"github.com/samber/do/v2"
)

type browser struct{}

func NewBrowser(i do.Injector) (port.Browser, error) {
	return &browser{}, nil
}

// Open starts the browser and does not wait for it.
func (b *browser) Open(url string) error {
	cmd, err := browserCommand(runtime.GOOS, url)
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("open browser: %w", err)
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

// browserCommand returns a command that runs without a shell, so that the "&"
// in url needs no quoting. For the same reason it avoids "cmd /c start".
func browserCommand(goos, url string) (*exec.Cmd, error) {
	switch goos {
	case "darwin":
		return exec.Command("open", url), nil
	case "linux":
		return exec.Command("xdg-open", url), nil
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", url), nil
	default:
		return nil, fmt.Errorf("open browser: unsupported platform %s", goos)
	}
}
