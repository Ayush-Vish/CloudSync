package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Config struct {
	AgentID             string `json:"agent_id"`
	AuthToken           string `json:"auth_token"`
	MasterURL           string `json:"master_url"`
	TotalStorageOffered uint64 `json:"total_storage_offered"`
	StoragePath         string `json:"storage_path"`
}

func SaveConfig(cfg Config) error {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	configDir := filepath.Join(homeDir, ".cloudsync")
	if err := os.MkdirAll(configDir, 0700); err != nil {
		return err
	}

	configFile := filepath.Join(configDir, "config.json")
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(configFile, data, 0600)
}

func LoadConfig() (Config, error) {
	var cfg Config
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return cfg, err
	}
	configFile := filepath.Join(homeDir, ".cloudsync", "config.json")
	data, err := os.ReadFile(configFile)
	if err != nil {
		return cfg, err
	}
	err = json.Unmarshal(data, &cfg)
	return cfg, err
}
