// Package config resolves skald's on-disk locations following the XDG Base
// Directory specification, with sensible fallbacks on every platform.
package config

import (
	"os"
	"path/filepath"
)

const appName = "skald"

// Config holds the resolved paths skald uses at runtime.
type Config struct {
	// DatabasePath is the SQLite database file.
	DatabasePath string
	// ConfigDir is where user configuration lives.
	ConfigDir string
	// TemplateDir is where user-provided export templates are looked up.
	TemplateDir string
}

// dataDir returns $XDG_DATA_HOME/skald (fallback: ~/.local/share/skald).
func dataDir() (string, error) {
	if dir := os.Getenv("XDG_DATA_HOME"); dir != "" {
		return filepath.Join(dir, appName), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "share", appName), nil
}

// configDir returns $XDG_CONFIG_HOME/skald (fallback: ~/.config/skald).
//
// os.UserConfigDir already honors XDG_CONFIG_HOME on Unix, so we build on it.
func configDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, appName), nil
}

// Load resolves all paths and ensures the required directories exist.
func Load() (*Config, error) {
	data, err := dataDir()
	if err != nil {
		return nil, err
	}
	cfgDir, err := configDir()
	if err != nil {
		return nil, err
	}

	cfg := &Config{
		DatabasePath: filepath.Join(data, appName+".db"),
		ConfigDir:    cfgDir,
		TemplateDir:  filepath.Join(cfgDir, "templates"),
	}

	for _, dir := range []string{data, cfgDir, cfg.TemplateDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
	}
	return cfg, nil
}
