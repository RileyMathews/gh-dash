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

func TestNormalizeListNil(t *testing.T) {
	result := normalizeList(nil)
	if result != nil {
		t.Fatalf("normalizeList(nil) = %v, want nil", result)
	}
}

func TestNormalizeListEmpty(t *testing.T) {
	result := normalizeList([]string{})
	if result != nil {
		t.Fatalf("normalizeList([]) = %v, want nil", result)
	}
}

func TestNormalizeListWhitespaceFiltered(t *testing.T) {
	input := []string{"  ", "", "\t", "valid"}
	result := normalizeList(input)
	if len(result) != 1 || result[0] != "valid" {
		t.Fatalf("normalizeList() = %v, want [valid]", result)
	}
}

func TestNormalizeListLowercasedAndTrimmed(t *testing.T) {
	input := []string{"  HELLO  ", "WoRLd"}
	result := normalizeList(input)
	if len(result) != 2 || result[0] != "hello" || result[1] != "world" {
		t.Fatalf("normalizeList() = %v, want [hello world]", result)
	}
}

func TestNormalizeListDuplicatesRemoved(t *testing.T) {
	input := []string{"Alice", "alice", "ALICE", "Bob", "bob"}
	result := normalizeList(input)
	if len(result) != 2 || result[0] != "alice" || result[1] != "bob" {
		t.Fatalf("normalizeList() = %v, want [alice bob]", result)
	}
}

func TestNormalizeListOrderPreserved(t *testing.T) {
	input := []string{"Zebra", "Apple", "zebra", "Banana", "apple"}
	result := normalizeList(input)
	if len(result) != 3 || result[0] != "zebra" || result[1] != "apple" || result[2] != "banana" {
		t.Fatalf("normalizeList() = %v, want [zebra apple banana]", result)
	}
}
