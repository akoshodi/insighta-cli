package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Config struct {
	APIBaseURL    string
	CredentialsDir string
}

type Credentials struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	Username     string `json:"username"`
	Email        string `json:"email"`
}

func Load() (*Config, error) {
	cfg := &Config{
		APIBaseURL:    os.Getenv("INSIGHTA_API_BASE_URL"),
		CredentialsDir: expandTilde("~/.insighta"),
	}
	if cfg.APIBaseURL == "" {
		cfg.APIBaseURL = "http://localhost:8000"
	}
	return cfg, nil
}

func (c *Config) CredentialsPath() string {
	return filepath.Join(c.CredentialsDir, "credentials.json")
}

func (c *Config) SaveCredentials(creds *Credentials) error {
	path := c.CredentialsPath()
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	data, err := json.Marshal(creds)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

func (c *Config) LoadCredentials() (*Credentials, error) {
	path := c.CredentialsPath()
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var creds Credentials
	err = json.Unmarshal(data, &creds)
	return &creds, err
}

func (c *Config) DeleteCredentials() error {
	path := c.CredentialsPath()
	return os.Remove(path)
}

func expandTilde(path string) string {
	if path == "~" || path[:2] == "~/" {
		home, _ := os.UserHomeDir()
		if path == "~" {
			return home
		}
		return filepath.Join(home, path[2:])
	}
	return path
}
