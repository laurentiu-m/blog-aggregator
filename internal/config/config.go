package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Config struct {
	DBURL           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

const configFileName = ".gatorconfig.json"

func Read() (Config, error) {
	path, err := getConfigPath()
	if err != nil {
		return Config{}, fmt.Errorf("error getting the config path: %w", err)
	}

	file, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("error reading the file: %w", err)
	}

	var cfg Config
	err = json.Unmarshal(file, &cfg)
	if err != nil {
		return Config{}, fmt.Errorf("error decoding the file: %w", err)
	}

	return cfg, nil
}

func (cfg *Config) SetUser(username string) error {
	path, err := getConfigPath()
	if err != nil {
		return fmt.Errorf("error getting the config path: %w", err)
	}

	cfg.CurrentUserName = username
	data, err := json.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("error to encode config: %w", err)
	}

	err = os.WriteFile(path, data, 0644)
	if err != nil {
		return fmt.Errorf("error writing config file: %w", err)
	}

	return nil
}

func getConfigPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("error getting home directory: %w", err)
	}

	fullpath := filepath.Join(homeDir, configFileName)

	return fullpath, nil
}
