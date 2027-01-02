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
	args, err := browserCommand(runtime.GOOS, url)
	if err != nil {
		return err
	}
	cmd := exec.Command(args[0], args[1:]...)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("open browser: %w", err)
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

// browserCommand returns a command that runs without a shell, so that the "&"
// in url needs no quoting. For the same reason it avoids "cmd /c start".
func browserCommand(goos, url string) ([]string, error) {
	switch goos {
	case "darwin":
		return []string{"open", url}, nil
	case "linux":
		return []string{"xdg-open", url}, nil
	case "windows":
		return []string{"rundll32", "url.dll,FileProtocolHandler", url}, nil
	default:
		return nil, fmt.Errorf("open browser: unsupported platform %s", goos)
	}
}
