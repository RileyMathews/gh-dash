package config

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/BurntSushi/toml"
)

const CurrentVersion = 1

// Config represents gh-dash user configuration.
type Config struct {
	Version int         `toml:"version"`
	Watch   WatchConfig `toml:"watch"`
}

// WatchConfig defines watched teams and members for watched-author sections.
type WatchConfig struct {
	Teams       []string `toml:"teams"`
	TeamMembers []string `toml:"team_members"`
}

// Load reads, parses, and validates the config file at path.
// If required is false and the file does not exist, found will be false and err nil.
func Load(path string, required bool) (cfg Config, found bool, err error) {
	_, statErr := os.Stat(path)
	if statErr != nil {
		if errors.Is(statErr, os.ErrNotExist) && !required {
			return Config{}, false, nil
		}
		if errors.Is(statErr, os.ErrNotExist) {
			return Config{}, false, fmt.Errorf("config file not found: %s", path)
		}
		return Config{}, false, statErr
	}

	if _, err := toml.DecodeFile(path, &cfg); err != nil {
		return Config{}, false, fmt.Errorf("failed to parse config file %s: %w", path, err)
	}

	if cfg.Version == 0 {
		cfg.Version = CurrentVersion
	}

	if cfg.Version != CurrentVersion {
		return Config{}, false, fmt.Errorf("unsupported config version %d (expected %d)", cfg.Version, CurrentVersion)
	}

	if err := validateWatchConfig(cfg.Watch); err != nil {
		return Config{}, false, err
	}

	cfg.Watch.Teams = normalizeList(cfg.Watch.Teams)
	cfg.Watch.TeamMembers = normalizeList(cfg.Watch.TeamMembers)

	return cfg, true, nil
}

func validateWatchConfig(cfg WatchConfig) error {
	for _, team := range cfg.Teams {
		trimmed := strings.TrimSpace(team)
		if trimmed == "" {
			return errors.New("watch.teams cannot contain empty values")
		}
		if !strings.Contains(trimmed, "/") {
			return fmt.Errorf("watch team %q must be in org/team format", team)
		}
	}

	for _, member := range cfg.TeamMembers {
		if strings.TrimSpace(member) == "" {
			return errors.New("watch.team_members cannot contain empty values")
		}
	}

	return nil
}

func normalizeList(values []string) []string {
	if len(values) == 0 {
		return nil
	}

	seen := make(map[string]struct{}, len(values))
	normalized := make([]string, 0, len(values))
	for _, value := range values {
		trimmed := strings.ToLower(strings.TrimSpace(value))
		if trimmed == "" {
			continue
		}
		if _, ok := seen[trimmed]; ok {
			continue
		}
		seen[trimmed] = struct{}{}
		normalized = append(normalized, trimmed)
	}

	return normalized
}
