package core

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

const appName = "gatapi"

// ConfigDir returns gatapi's directory under the XDG config home.
// As the XDG Base Directory spec requires, a relative XDG_CONFIG_HOME is
// ignored and ~/.config is used.
func ConfigDir() (string, error) {
	if dir := os.Getenv("XDG_CONFIG_HOME"); filepath.IsAbs(dir) {
		return filepath.Join(dir, appName), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve config directory: %w", err)
	}
	return filepath.Join(home, ".config", appName), nil
}

// DataDir returns gatapi's directory under the XDG data home. A relative
// XDG_DATA_HOME is ignored, as in ConfigDir, and ~/.local/share is used.
func DataDir() (string, error) {
	if dir := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(dir) {
		return filepath.Join(dir, appName), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve data directory: %w", err)
	}
	return filepath.Join(home, ".local", "share", appName), nil
}

// InitConfig reads configFile into viper. When configFile is empty it reads
// config.toml in ConfigDir, which is allowed not to exist yet. A file named
// explicitly must exist, and a file that exists must be readable.
func InitConfig(configFile string) error {
	explicit := configFile != ""
	if !explicit {
		dir, err := ConfigDir()
		if err != nil {
			return err
		}
		configFile = filepath.Join(dir, "config.toml")
	}

	viper.SetConfigFile(configFile)
	err := viper.ReadInConfig()
	if err == nil || (!explicit && errors.Is(err, os.ErrNotExist)) {
		return nil
	}
	return fmt.Errorf("read config file %s: %w", configFile, err)
}
