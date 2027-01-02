package core

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"
)

func setupHome(t *testing.T) (home, xdg string) {
	t.Helper()
	home, xdg = t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", xdg)
	viper.Reset()
	t.Cleanup(viper.Reset)
	return home, xdg
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestConfigDir(t *testing.T) {
	home, xdg := setupHome(t)
	fallback := filepath.Join(home, ".config", "gatapi")

	for name, tt := range map[string]struct{ env, want string }{
		"absolute": {xdg, filepath.Join(xdg, "gatapi")},
		"relative": {"relative/path", fallback},
		"empty":    {"", fallback},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("XDG_CONFIG_HOME", tt.env)
			got, err := ConfigDir()
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("ConfigDir() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDataDir(t *testing.T) {
	home, _ := setupHome(t)
	xdg := t.TempDir()
	fallback := filepath.Join(home, ".local", "share", "gatapi")

	for name, tt := range map[string]struct{ env, want string }{
		"absolute": {xdg, filepath.Join(xdg, "gatapi")},
		"relative": {"relative/path", fallback},
		"empty":    {"", fallback},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("XDG_DATA_HOME", tt.env)
			got, err := DataDir()
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("DataDir() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestInitConfigReadsDefaultFile(t *testing.T) {
	_, xdg := setupHome(t)
	writeFile(t, filepath.Join(xdg, "gatapi", "config.toml"), "sample = 'default'\n")

	if err := InitConfig(""); err != nil {
		t.Fatal(err)
	}
	if got := viper.GetString("sample"); got != "default" {
		t.Errorf("sample = %q, want %q", got, "default")
	}
}

func TestInitConfigReadsExplicitFile(t *testing.T) {
	_, xdg := setupHome(t)
	writeFile(t, filepath.Join(xdg, "gatapi", "config.toml"), "sample = 'default'\n")
	file := filepath.Join(t.TempDir(), "other.toml")
	writeFile(t, file, "sample = 'explicit'\n")

	if err := InitConfig(file); err != nil {
		t.Fatal(err)
	}
	if got := viper.GetString("sample"); got != "explicit" {
		t.Errorf("sample = %q, want %q", got, "explicit")
	}
}

func TestInitConfigAllowsMissingDefaultFile(t *testing.T) {
	setupHome(t)
	if err := InitConfig(""); err != nil {
		t.Errorf("InitConfig() = %v, want nil", err)
	}
}

func TestInitConfigRejectsMissingExplicitFile(t *testing.T) {
	setupHome(t)
	if err := InitConfig(filepath.Join(t.TempDir(), "missing.toml")); err == nil {
		t.Error("InitConfig() = nil, want error")
	}
}

func TestInitConfigRejectsBrokenFile(t *testing.T) {
	_, xdg := setupHome(t)
	writeFile(t, filepath.Join(xdg, "gatapi", "config.toml"), "broken = \n")
	if err := InitConfig(""); err == nil {
		t.Error("InitConfig() = nil, want error")
	}
}
