package config

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Mode          string `yaml:"mode"`
	Notifications struct {
		Enabled bool `yaml:"enabled"`
	} `yaml:"notifications"`
	Cache struct {
		Enabled bool   `yaml:"enabled"`
		Path    string `yaml:"path"`
	} `yaml:"cache"`
	Connection struct {
		Mode       string   `yaml:"mode"`
		APIID      int      `yaml:"api_id"`
		APIHash    string   `yaml:"api_hash"`
		BotToken   string   `yaml:"bot_token"`
		Phone      string   `yaml:"phone"`
		Endpoints  []string `yaml:"endpoints"`
	} `yaml:"connection"`
}

func DefaultConfig() *Config {
	home, _ := os.UserHomeDir()
	return &Config{
		Mode: "normal",
		Notifications: struct {
			Enabled bool `yaml:"enabled"`
		}{Enabled: true},
		Cache: struct {
			Enabled bool   `yaml:"enabled"`
			Path    string `yaml:"path"`
		}{Enabled: true, Path: filepath.Join(home, ".tgx", "cache.db")},
		Connection: struct {
			Mode       string   `yaml:"mode"`
			APIID      int      `yaml:"api_id"`
			APIHash    string   `yaml:"api_hash"`
			BotToken   string   `yaml:"bot_token"`
			Phone      string   `yaml:"phone"`
			Endpoints  []string `yaml:"endpoints"`
		}{Mode: "normal", APIID: 17347, APIHash: "344583e45741c457fe1862106095a5eb"},
	}
}

func Load(path string) (*Config, error) {
	cfg := DefaultConfig()

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, err
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

func Save(cfg *Config, path string) error {
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}
