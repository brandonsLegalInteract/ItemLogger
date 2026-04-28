package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Config struct {
	Organization        string `json:"organization"`
	Project             string `json:"project"`
	PersonalAccessToken string `json:"personalAccessToken"`
	ApiVersion          string `json:"apiVersion"`
	WikiProject         string `json:"wikiProject"`
	WikiIdentifier      string `json:"wikiIdentifier"`
}

func (c *Config) BaseURL() string {
	return fmt.Sprintf("https://dev.azure.com/%s/%s/_apis", c.Organization, c.Project)
}

func (c *Config) WikiBaseURL() string {
	proj := c.WikiProject
	if proj == "" {
		proj = c.Project
	}
	return fmt.Sprintf("https://dev.azure.com/%s/%s/_apis", c.Organization, proj)
}

func (c *Config) OrgBaseURL() string {
	return fmt.Sprintf("https://dev.azure.com/%s/_apis", c.Organization)
}

func DefaultPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		if home, err2 := os.UserHomeDir(); err2 == nil {
			dir = home
		}
	}
	return filepath.Join(dir, "devops", "config.json")
}

// EnsureExists creates a template config at path if it does not yet exist.
// Returns true if a new file was created.
func EnsureExists(path string) (bool, error) {
	if path == "" {
		path = DefaultPath()
	}
	if _, err := os.Stat(path); err == nil {
		return false, nil
	} else if !os.IsNotExist(err) {
		return false, err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return false, fmt.Errorf("failed to create config directory: %w", err)
	}

	template := Config{ApiVersion: "7.1"}
	data, err := json.MarshalIndent(template, "", "  ")
	if err != nil {
		return false, err
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return false, fmt.Errorf("failed to write config template: %w", err)
	}
	return true, nil
}

func Load(path string) (*Config, error) {
	if path == "" {
		path = DefaultPath()
	}

	created, err := EnsureExists(path)
	if err != nil {
		return nil, err
	}
	if created {
		return nil, fmt.Errorf(
			"config file created at %s\n"+
				"Fill in 'organization', 'project', and 'personalAccessToken' (or set DEVOPS_PAT env var), then re-run.",
			path,
		)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file %s: %w", path, err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("invalid config file %s: %w", path, err)
	}

	if cfg.ApiVersion == "" {
		cfg.ApiVersion = "7.1"
	}

	if cfg.Organization == "" || cfg.Project == "" {
		return nil, fmt.Errorf("'organization' and 'project' must be set in %s", path)
	}

	// Auth (PAT or OAuth) is resolved by internal/auth at runtime — no need to
	// fail here if PAT is empty. The DEVOPS_PAT env var is also handled there.

	return &cfg, nil
}
