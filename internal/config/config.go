package config

import (
	"encoding/json"
	"path"
	"fmt"
	"io"
	"os"
)

type Config struct {
	DbUrl           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

const configFileName = ".rssconfig.json"

func (c *Config) SetUser(name string) error {
	c.CurrentUserName = name
	err := write(c)
	if err != nil {
		return err
	}
	return nil
}

func Read() (*Config, error) {
	file, err := getConfigFilePath()
	if err != nil {
		return nil, err
	}
	f, err := os.Open(file)
	if err != nil {
		return nil, fmt.Errorf("error openining %s file: %w", configFileName, err)
	}
	defer f.Close()

	data, err := io.ReadAll(f)
	if err != nil {
		return nil, fmt.Errorf("error reading file %s: %w", configFileName, err)
	}

	var config *Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("error unmarshaling data: %w", err)
	}
	return config, nil
}

func getConfigFilePath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("error getting home dir: %w", err)
	}
	return path.Join(homeDir, configFileName) , nil
}

func write(c *Config) error {
	file, err := getConfigFilePath()
	if err != nil {
		return err
	}
	data, err := json.Marshal(*c)
	if err != nil {
		return fmt.Errorf("error marshaling file %s: %w", configFileName, err)
	}
	if err := os.WriteFile(file, data, 0666); err != nil {
		return fmt.Errorf("error writing to file: %w", err)
	}
	return nil
}
