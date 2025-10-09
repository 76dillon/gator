package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const configFileName = ".gatorconfig.json"

// go
type Config struct {
    DBURL           string `json:"db_url"`
    CurrentUserName string `json:"current_user_name"`
}

func (c *Config) SetUser(name string) error {
	c.CurrentUserName = name
	return write(*c)
}

func Read() (Config, error) {
	jsonFilePath, err := getConfigFilePath()
	if err != nil {
		return Config{}, err
	}
	bytes, err := os.ReadFile(jsonFilePath)
	if err != nil {
		return Config{}, err
	}
	var cfg Config
	err = json.Unmarshal(bytes, &cfg)
	if err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func getConfigFilePath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	jsonFilePath := filepath.Join(homeDir, configFileName)
	return jsonFilePath, nil
}

func write(cfg Config) error {
    data, err := json.Marshal(cfg) // or MarshalIndent
    if err != nil {
        return err
    }
    path, err := getConfigFilePath()
    if err != nil {
        return err
    }
    if err := os.WriteFile(path, data, 0644); err != nil {
        return err
    }
    return nil
}

