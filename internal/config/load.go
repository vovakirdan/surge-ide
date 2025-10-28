package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"gopkg.in/yaml.v3"
)

const (
	DefaultPath      = "~/.surge-ide/config.yaml"
	LeftDefaultWidth = 32
)

var Themes = []string{"dark", "light"} // todo make it dynamic
var DirectoryIcons = map[string]map[string]string{
	"emoji": {
		"dirClosed": "📁",
		"dirOpen":   "📂",
		"file":      "📄",
	},
	"ascii": {
		"dirClosed": "[d]",
		"dirOpen":   "[D]",
		"file":      "[f]",
	},
	"none": {
		"dirClosed": "",
		"dirOpen":   "",
		"file":      "",
	},
}

// GetDirectoryIconsKeys возвращает массив ключей из DirectoryIcons
func GetDirectoryIconsKeys() []string {
	keys := make([]string, 0, len(DirectoryIcons))
	for k := range DirectoryIcons {
		keys = append(keys, k)
	}
	return keys
}

// expand "~" to home dir
func expandUser(path string) (string, error) {
	if len(path) > 1 && path[:2] == "~/" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, path[2:]), nil
	}
	return path, nil
}

// ensure ~/.surge-ide exists
func ensureDir(path string) error {
	dir := filepath.Dir(path)
	return os.MkdirAll(dir, 0o755)
}

func (c *Config) Validate() error {
	if !slices.Contains(Themes, c.UI.Theme) {
		return fmt.Errorf("invalid theme: %s", c.UI.Theme)
	}
	if _, ok := DirectoryIcons[c.UI.DirectoryIcons]; !ok {
		return fmt.Errorf("invalid directory icons: %s", c.UI.DirectoryIcons)
	}
	if c.UI.StatusFlash <= 0 {
		return fmt.Errorf("status flash must be greater than 0")
	}
	if c.Layout.LeftWidth <= 0 {
		return fmt.Errorf("left width must be greater than 0")
	}
	if c.Layout.Refresh < 0 {
		return fmt.Errorf("refresh must be greater or equal to 0")
	}
	if c.Git.Icons.Added == "" {
		c.Git.Icons.Added = Default().Git.Icons.Added
	}
	if c.Git.Icons.Modified == "" {
		c.Git.Icons.Modified = Default().Git.Icons.Modified
	}
	return nil
}

// Load from path, create default file if not exists.
// NOTE: later we will override "path" via CLI/env; keep a placeholder.
func LoadOrCreate(path string) (*Config, string, error) {
	if path == "" {
		path = DefaultPath // placeholder; will be overridden by CLI/ENV later
	}
	p, err := expandUser(path)
	if err != nil {
		return nil, "", err
	}

	if _, err := os.Stat(p); errors.Is(err, fs.ErrNotExist) {
		// create with defaults
		if err := ensureDir(p); err != nil {
			return nil, "", err
		}
		cfg := Default()
		if err := save(p, cfg); err != nil {
			return nil, "", err
		}
		return cfg, p, nil
	}

	// read existing
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, "", err
	}
	cfg := Default()
	if err := yaml.Unmarshal(b, cfg); err != nil {
		return nil, "", err
	}
	if err := cfg.Validate(); err != nil {
		return nil, "", err
	}
	return cfg, p, nil
}

func save(path string, cfg *Config) error {
	b, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

// Save persists configuration to the specified path (expanding "~" if present).
func Save(path string, cfg *Config) error {
	if path == "" {
		path = DefaultPath
	}
	p, err := expandUser(path)
	if err != nil {
		return err
	}
	if err := ensureDir(p); err != nil {
		return err
	}
	return save(p, cfg)
}
