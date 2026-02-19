package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolvePathFlagOverridesEnv(t *testing.T) {
	t.Setenv(EnvConfigPath, "from-env.toml")

	path, required, err := ResolvePath("from-flag.toml")
	if err != nil {
		t.Fatalf("ResolvePath() unexpected error: %v", err)
	}

	expected, _ := filepath.Abs("from-flag.toml")
	if path != expected {
		t.Fatalf("path mismatch: got %q want %q", path, expected)
	}
	if !required {
		t.Fatal("required should be true for explicit flag path")
	}
}

func TestResolvePathUsesEnv(t *testing.T) {
	t.Setenv(EnvConfigPath, "from-env.toml")

	path, required, err := ResolvePath("")
	if err != nil {
		t.Fatalf("ResolvePath() unexpected error: %v", err)
	}

	expected, _ := filepath.Abs("from-env.toml")
	if path != expected {
		t.Fatalf("path mismatch: got %q want %q", path, expected)
	}
	if !required {
		t.Fatal("required should be true for env path")
	}
}

func TestResolvePathUsesDefaultXDG(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv(EnvConfigPath, "")

	path, required, err := ResolvePath("")
	if err != nil {
		t.Fatalf("ResolvePath() unexpected error: %v", err)
	}

	expected := filepath.Join(dir, "gh-dash", "config.toml")
	if path != expected {
		t.Fatalf("path mismatch: got %q want %q", path, expected)
	}
	if required {
		t.Fatal("required should be false for default path")
	}
}

func TestResolvePathUserConfigDirError(t *testing.T) {
	// Force os.UserConfigDir to fail by clearing all known env vars.
	for _, key := range []string{"XDG_CONFIG_HOME", "HOME", "APPDATA", "LOCALAPPDATA"} {
		if _, exists := os.LookupEnv(key); exists {
			t.Setenv(key, "")
		}
	}

	_, _, err := ResolvePath("")
	if err == nil {
		t.Fatal("ResolvePath() expected error when user config dir is unavailable")
	}
}
