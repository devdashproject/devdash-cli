package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/devdashproject/devdash-cli/internal/api"
)

const (
	DefaultAPIURL      = "https://devdash-prime.up.railway.app"
	DefaultFrontendURL = "https://dev-dash-blue.vercel.app"
	DefaultCloseGate   = "push"
	DefaultConfigDir   = ".config/dev-dash"
	TokenFileName      = "token"
	SettingsFileName   = "settings.json"
	ProjectFileName    = ".devdash"
)

// ProjectFile represents the .devdash file in a repo root.
type ProjectFile struct {
	ProjectID   string `json:"project_id"`
	APIURL      string `json:"api_url,omitempty"`
	FrontendURL string `json:"frontend_url,omitempty"`
	CloseGate   string `json:"close_gate,omitempty"`
}

// Config holds resolved configuration from all sources.
type Config struct {
	ProjectID     string
	ProjectSource string // ProjectSourceFile or ProjectSourceEnv; empty when no project is set
	APIURL        string
	APIURLSource  string
	FrontendURL   string
	CloseGate     string
	Token         string
	TokenSource   string // "DEVDASH_TOKEN env var" or the token file path; empty if no token
	ConfigDir     string
}

// Where Config.ProjectID came from. The --project flag is applied by the
// commands package and reported there as "--project".
const (
	ProjectSourceFile = ".devdash file"
	ProjectSourceEnv  = "DD_PROJECT_ID"
)

// TokenEnvVar supplies an API token without a token file; it wins over the file.
const TokenEnvVar = "DEVDASH_TOKEN"

// Load resolves configuration from env vars, .devdash file, and defaults.
func Load() (*Config, error) {
	cfg := &Config{
		APIURL:       DefaultAPIURL,
		APIURLSource: "built-in default",
		FrontendURL:  DefaultFrontendURL,
		CloseGate:    DefaultCloseGate,
	}

	// Config directory
	cfg.ConfigDir = os.Getenv("DD_CONFIG_DIR")
	if cfg.ConfigDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("cannot determine home directory: %w", err)
		}
		cfg.ConfigDir = filepath.Join(home, DefaultConfigDir)
	}

	// The endpoint must come from user-owned configuration, never a repository.
	// A checked-out .devdash file may be controlled by someone else.
	settingsPath := filepath.Join(cfg.ConfigDir, SettingsFileName)
	if data, err := os.ReadFile(settingsPath); err == nil {
		var settings struct {
			APIURL string `json:"api_url"`
		}
		if err := json.Unmarshal(data, &settings); err != nil {
			return nil, fmt.Errorf("invalid %s: %w", settingsPath, err)
		}
		if settings.APIURL != "" {
			cfg.APIURL = settings.APIURL
			cfg.APIURLSource = settingsPath
		}
	} else if !os.IsNotExist(err) {
		return nil, fmt.Errorf("cannot read %s: %w", settingsPath, err)
	}

	// Load .devdash project file (walk up from cwd to find it)
	if pf, err := findProjectFile(); err == nil {
		if pf.ProjectID != "" {
			cfg.ProjectID = pf.ProjectID
			cfg.ProjectSource = ProjectSourceFile
		}
		if pf.FrontendURL != "" {
			cfg.FrontendURL = pf.FrontendURL
		}
		if pf.CloseGate != "" {
			cfg.CloseGate = pf.CloseGate
		}
	}

	// Environment variable overrides (highest priority)
	if v := os.Getenv("DD_PROJECT_ID"); v != "" {
		cfg.ProjectID = v
		cfg.ProjectSource = ProjectSourceEnv
	}
	if v := os.Getenv("DD_API_URL"); v != "" {
		cfg.APIURL = v
		cfg.APIURLSource = "DD_API_URL environment variable"
	}
	if err := api.ValidateEndpoint(cfg.APIURL); err != nil {
		return nil, fmt.Errorf("invalid API URL from %s: %w", cfg.APIURLSource, err)
	}

	// Load token: DEVDASH_TOKEN env var wins over the token file
	if v := strings.TrimSpace(os.Getenv(TokenEnvVar)); v != "" {
		cfg.Token = v
		cfg.TokenSource = TokenEnvVar + " env var"
	} else if token, err := loadToken(cfg.ConfigDir); err == nil && token != "" {
		cfg.Token = token
		cfg.TokenSource = cfg.TokenFilePath()
	}

	return cfg, nil
}

// TokenFilePath returns the path to the token file.
func (c *Config) TokenFilePath() string {
	if v := os.Getenv("DD_TOKEN_FILE"); v != "" {
		return v
	}
	return filepath.Join(c.ConfigDir, TokenFileName)
}

// SaveToken writes the token to the config directory with secure permissions.
func (c *Config) SaveToken(token string) error {
	if err := os.MkdirAll(c.ConfigDir, 0700); err != nil {
		return fmt.Errorf("cannot create config directory: %w", err)
	}
	path := c.TokenFilePath()
	return os.WriteFile(path, []byte(token), 0600)
}

// RequireToken returns the token or an error if not authenticated.
func (c *Config) RequireToken() (string, error) {
	if c.Token == "" {
		return "", fmt.Errorf(`not logged in. Authenticate with one of:
  devdash login                  Browser sign-in
  devdash login --token=dd_...   Save an existing API token (headless/CI)
  export DEVDASH_TOKEN=dd_...    Use a token without saving it
More: devdash help auth`)
	}
	return c.Token, nil
}

const noProjectMsg = `no project configured for this directory.
  See your projects:      devdash project list
  Use one for this call:  devdash <command> --project=<id>     (or DD_PROJECT_ID=<id>)
  Link this repo:         devdash link <id>
(A full issue UUID needs no project: devdash show <uuid>)`

// RequireProjectID returns the project ID or an error if not configured.
func (c *Config) RequireProjectID() (string, error) {
	if c.ProjectID == "" {
		return "", errors.New(noProjectMsg)
	}
	return c.ProjectID, nil
}

func loadToken(configDir string) (string, error) {
	path := os.Getenv("DD_TOKEN_FILE")
	if path == "" {
		path = filepath.Join(configDir, TokenFileName)
	}

	// Check permissions
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	mode := info.Mode().Perm()
	if mode&0077 != 0 {
		// Fix permissions silently
		_ = os.Chmod(path, 0600)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}

func findProjectFile() (*ProjectFile, error) {
	dir, err := os.Getwd()
	if err != nil {
		return nil, err
	}

	for {
		path := filepath.Join(dir, ProjectFileName)
		data, err := os.ReadFile(path)
		if err == nil {
			var pf ProjectFile
			if err := json.Unmarshal(data, &pf); err != nil {
				return nil, fmt.Errorf("invalid %s: %w", path, err)
			}
			return &pf, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return nil, fmt.Errorf("%s not found", ProjectFileName)
}
