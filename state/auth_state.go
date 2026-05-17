package state

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func dir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home dir: %w", err)
	}
	return filepath.Join(home, ".gopost"), nil
}

func configPath() (string, error) {
	d, err := dir()
	if err != nil {
		return "", err
	}

	return filepath.Join(d, "config.json"), nil
}

func SaveAuthConfig(cfg *AuthConfig) error {
	d, err := dir()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(d, 0755); err != nil {
		return fmt.Errorf("failed to create state dir: %w", err)
	}

	path, err := configPath()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(path, data, 0666); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	return nil
}

func LoadAuthConfig() (*AuthConfig, error) {
	path, err := configPath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	var cfg AuthConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config %w", err)
	}

	return &cfg, nil
}

func AuthConfigExists() bool {
	path, err := configPath()
	if err != nil {
		return false
	}

	_, err = os.Stat(path)
	return err == nil
}
