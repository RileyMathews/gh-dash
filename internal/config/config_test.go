package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadMissingOptional(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")

	_, found, err := Load(path, false)
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}
	if found {
		t.Fatal("Load() found should be false for missing optional config")
	}
}

func TestLoadMissingRequired(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")

	_, _, err := Load(path, true)
	if err == nil {
		t.Fatal("Load() expected error for missing required config")
	}
}

func TestLoadValidConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")

	content := `version = 1

[watch]
teams = ["Acme/Platform", "acme/platform"]
team_members = ["Alice", "alice", "bob"]
`

	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile() error: %v", err)
	}

	cfg, found, err := Load(path, true)
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}
	if !found {
		t.Fatal("Load() found should be true")
	}
	if len(cfg.Watch.Teams) != 1 {
		t.Fatalf("expected 1 normalized team, got %d", len(cfg.Watch.Teams))
	}
	if cfg.Watch.Teams[0] != "acme/platform" {
		t.Fatalf("team normalization mismatch: %q", cfg.Watch.Teams[0])
	}
	if len(cfg.Watch.TeamMembers) != 2 {
		t.Fatalf("expected 2 normalized members, got %d", len(cfg.Watch.TeamMembers))
	}
}

func TestLoadRejectsMalformedTeam(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")

	content := `version = 1

[watch]
teams = ["platform"]
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile() error: %v", err)
	}

	_, _, err := Load(path, true)
	if err == nil {
		t.Fatal("Load() expected error for malformed team")
	}
}
