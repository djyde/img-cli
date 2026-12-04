// Package config loads and saves the CLI's settings and resolves them
// against environment variables.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

// Environment variables that override the config file.
const (
	EnvAPIKey    = "VIBETOKEN_API_KEY"
	EnvBaseURL   = "VIBETOKEN_BASE_URL"
	EnvOutput    = "VIBETOKEN_OUTPUT"
	EnvConfigDir = "VIBETOKEN_CONFIG_DIR"
)

// DefaultBaseURL is the VibeToken API origin.
const DefaultBaseURL = "https://vibetoken.cn"

// Config is the on-disk configuration. Every field is optional.
type Config struct {
	APIKey  string `json:"api_key,omitempty"`
	BaseURL string `json:"base_url,omitempty"`
	Output  string `json:"output,omitempty"`
}

// Keys lists the settable keys in a stable order.
var Keys = []string{"api_key", "base_url", "output"}

// SecretKeys are masked when printed.
var SecretKeys = map[string]bool{"api_key": true}

func (c *Config) field(key string) (*string, error) {
	switch key {
	case "api_key":
		return &c.APIKey, nil
	case "base_url":
		return &c.BaseURL, nil
	case "output":
		return &c.Output, nil
	}
	keys := append([]string(nil), Keys...)
	sort.Strings(keys)
	return nil, fmt.Errorf("unknown config key %q (valid keys: %v)", key, keys)
}

// Get returns the value stored for key.
func (c *Config) Get(key string) (string, error) {
	p, err := c.field(key)
	if err != nil {
		return "", err
	}
	return *p, nil
}

// Set stores value for key. An empty value clears it.
func (c *Config) Set(key, value string) error {
	p, err := c.field(key)
	if err != nil {
		return err
	}
	if key == "output" && value != "" && value != "text" && value != "json" {
		return fmt.Errorf("output must be text or json, got %q", value)
	}
	*p = value
	return nil
}

// Dir returns the directory holding config.json.
func Dir() (string, error) {
	if d := os.Getenv(EnvConfigDir); d != "" {
		return d, nil
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "vibetoken"), nil
}

// Path returns the config file path.
func Path() (string, error) {
	d, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "config.json"), nil
}

// Load reads the config file. A missing file yields an empty config.
func Load() (*Config, error) {
	p, err := Path()
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return &Config{}, nil
	}
	if err != nil {
		return nil, err
	}
	var c Config
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, fmt.Errorf("parse %s: %w", p, err)
	}
	return &c, nil
}

// Save writes the config file with owner-only permissions, since it holds keys.
func (c *Config) Save() error {
	p, err := Path()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

// Resolved holds effective settings after applying env overrides.
type Resolved struct {
	APIKey       string
	APIKeySource string // SourceEnv, SourceKeyring, SourceFile, or ""
	BaseURL      string
	Output       string
}

// Resolve applies environment variables over stored settings. The API key
// comes from $VIBETOKEN_API_KEY, then the OS keyring, then the config file.
func (c *Config) Resolve() Resolved {
	pick := func(env, file string) string {
		if v := os.Getenv(env); v != "" {
			return v
		}
		return file
	}
	r := Resolved{
		BaseURL: pick(EnvBaseURL, c.BaseURL),
		Output:  pick(EnvOutput, c.Output),
	}
	switch {
	case os.Getenv(EnvAPIKey) != "":
		r.APIKey, r.APIKeySource = os.Getenv(EnvAPIKey), SourceEnv
	default:
		if k := KeyringGet(); k != "" {
			r.APIKey, r.APIKeySource = k, SourceKeyring
		} else if c.APIKey != "" {
			r.APIKey, r.APIKeySource = c.APIKey, SourceFile
		}
	}
	if r.BaseURL == "" {
		r.BaseURL = DefaultBaseURL
	}
	return r
}

// Mask hides all but the start and end of a secret.
func Mask(s string) string {
	if s == "" {
		return ""
	}
	if len(s) <= 14 {
		return "****"
	}
	return s[:10] + "…" + s[len(s)-4:]
}
