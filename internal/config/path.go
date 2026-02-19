package config

import (
	"fmt"
	"os"
	"path/filepath"
)

const EnvConfigPath = "GH_DASH_CONFIG"

// ResolvePath resolves the config path using precedence:
// explicit flag, environment variable, then XDG default.
// required is true when path comes from flag or environment override.
func ResolvePath(flagPath string) (path string, required bool, err error) {
	if flagPath != "" {
		absPath, err := filepath.Abs(flagPath)
		if err != nil {
			return "", false, err
		}
		return absPath, true, nil
	}

	if envPath := os.Getenv(EnvConfigPath); envPath != "" {
		absPath, err := filepath.Abs(envPath)
		if err != nil {
			return "", false, err
		}
		return absPath, true, nil
	}

	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", false, fmt.Errorf("unable to resolve user config directory: %w", err)
	}

	return filepath.Join(configDir, "gh-dash", "config.toml"), false, nil
}
