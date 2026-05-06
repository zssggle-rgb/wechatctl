package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const configDir = ".config/wechatctl"

// Config represents the wechatctl configuration
type Config struct {
	Version   string            `json:"version"`
	DataPath  string            `json:"data_path"`
	Keys      map[string]string `json:"keys"`
	FallbackKey string          `json:"fallback_key"`
}

// Load loads configuration from ~/.config/wechatctl/config.json
func Load() (*Config, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	configPath := filepath.Join(home, configDir, "config.json")
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("config not found at %s: %w", configPath, err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	return &cfg, nil
}

// Save saves configuration to ~/.config/wechatctl/config.json
func Save(cfg *Config) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	dir := filepath.Join(home, configDir)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create config dir: %w", err)
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	configPath := filepath.Join(dir, "config.json")
	if err := os.WriteFile(configPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	return nil
}

// LoadOrTryWechatCli loads wechatctl config, or tries to load wechat-cli config as fallback
func LoadOrTryWechatCli() (*Config, error) {
	cfg, err := Load()
	if err == nil {
		return cfg, nil
	}

	// Try loading wechat-cli config as fallback
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("no wechatctl or wechat-cli config found")
	}

	wechatCliPath := filepath.Join(home, ".config/wechat-cli/config.json")
	data, err := os.ReadFile(wechatCliPath)
	if err != nil {
		return nil, fmt.Errorf("no config found (tried wechatctl and wechat-cli)")
	}

	var cliCfg struct {
		DataPath string            `json:"data_path"`
		Keys     map[string]string `json:"keys"`
		Key      string            `json:"key"`
	}
	if err := json.Unmarshal(data, &cliCfg); err != nil {
		return nil, fmt.Errorf("failed to parse wechat-cli config: %w", err)
	}

	return &Config{
		Version:     "1.0.0",
		DataPath:    cliCfg.DataPath,
		Keys:        cliCfg.Keys,
		FallbackKey: cliCfg.Key,
	}, nil
}
