package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"gitshek/internal/engine/security"
)

type Config struct {
	GitHubToken string `json:"github_token"`
}

func configPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
return filepath.Join(home, ".gitshek", "config.json"), nil
}

func SaveGitHubToken(token string) error {
	path, err := configPath()
	if err != nil {
		return err
	}

	encToken, err := security.Encrypt(token)
	if err != nil {
		return err
	}

	cfg := Config{GitHubToken: encToken}

	data, _ := json.MarshalIndent(cfg, "", "  ")
	os.MkdirAll(filepath.Dir(path), 0700)

	if err := os.WriteFile(path, data, 0600); err != nil {
		return err
	}

	fmt.Printf("🔒 Token saved securely at %s\n", path)
	return nil
}

func LoadGitHubToken() (string, error) {
	path, err := configPath()
	if err != nil {
		return "", err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("no token found, please run 'gitshek login' first")
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return "", err
	}

	token, err := security.Decrypt(cfg.GitHubToken)
	if err != nil {
		return "", err
	}

	return token, nil
}
