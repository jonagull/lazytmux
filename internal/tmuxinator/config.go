package tmuxinator

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// IsInstalled returns true if tmuxinator is available.
func IsInstalled() bool {
	_, err := os.Stat("/usr/bin/tmuxinator")
	if err == nil {
		return true
	}
	// Check PATH via exec
	paths := strings.Split(os.Getenv("PATH"), ":")
	for _, p := range paths {
		if _, err := os.Stat(filepath.Join(p, "tmuxinator")); err == nil {
			return true
		}
	}
	return false
}

// ConfigDir returns the tmuxinator config directory.
// Checks TMUXINATOR_CONFIG env, then XDG ~/.config/tmuxinator, then ~/.tmuxinator.
func ConfigDir() string {
	if dir := os.Getenv("TMUXINATOR_CONFIG"); dir != "" {
		return dir
	}
	home, _ := os.UserHomeDir()
	// XDG location (used by newer tmuxinator versions)
	xdg := filepath.Join(home, ".config", "tmuxinator")
	if _, err := os.Stat(xdg); err == nil {
		return xdg
	}
	return filepath.Join(home, ".tmuxinator")
}

// LoadAll reads all tmuxinator configs from ~/.tmuxinator/*.yml.
func LoadAll() ([]TmuxinatorConfig, error) {
	dir := ConfigDir()
	// Create dir if it doesn't exist
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create config dir: %w", err)
	}
	pattern := filepath.Join(dir, "*.yml")
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return nil, fmt.Errorf("glob configs: %w", err)
	}

	var configs []TmuxinatorConfig
	for _, path := range matches {
		cfg, err := LoadFile(path)
		if err != nil {
			// Skip invalid files but continue
			continue
		}
		configs = append(configs, cfg)
	}
	return configs, nil
}

// LoadFile reads and parses a single tmuxinator config file.
func LoadFile(path string) (TmuxinatorConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return TmuxinatorConfig{}, fmt.Errorf("read %s: %w", path, err)
	}

	var raw map[string]interface{}
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return TmuxinatorConfig{}, fmt.Errorf("parse %s: %w", path, err)
	}

	cfg := TmuxinatorConfig{
		RawYAML: string(data),
		Path:    path,
	}

	// Name: prefer yaml field, fall back to filename
	if name, ok := raw["name"].(string); ok && name != "" {
		cfg.Name = name
	} else {
		base := filepath.Base(path)
		cfg.Name = strings.TrimSuffix(base, filepath.Ext(base))
	}

	if root, ok := raw["root"].(string); ok {
		cfg.Root = expandHome(root)
	}

	// Parse windows
	if windows, ok := raw["windows"].([]interface{}); ok {
		for _, w := range windows {
			win := parseWindow(w)
			cfg.Windows = append(cfg.Windows, win)
		}
	}

	return cfg, nil
}

func parseWindow(raw interface{}) Window {
	switch v := raw.(type) {
	case string:
		return Window{Name: v}
	case map[string]interface{}:
		for name, content := range v {
			win := Window{Name: name}
			if content == nil {
				return win
			}
			switch cv := content.(type) {
			case map[string]interface{}:
				if layout, ok := cv["layout"].(string); ok {
					win.Layout = layout
				}
				win.Panes = cv["panes"]
			case []interface{}:
				win.Panes = cv
			}
			return win
		}
	}
	return Window{}
}

func expandHome(path string) string {
	if strings.HasPrefix(path, "~/") {
		home, _ := os.UserHomeDir()
		return filepath.Join(home, path[2:])
	}
	return path
}
