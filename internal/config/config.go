package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	ServerAddress   string `env:"SERVER_ADDRESS"   envDefault:":50051"`
	StoragePath     string `env:"STORAGE_PATH"     envDefault:"./storage/local"`
	MaxUploadConn   int    `env:"MAX_UPLOAD_CONN"   envDefault:"10"`
	MaxDownloadConn int    `env:"MAX_DOWNLOAD_CONN" envDefault:"10"`
	MaxListConn     int    `env:"MAX_LIST_CONN"     envDefault:"100"`
	LogLevel        string `env:"LOG_LEVEL"        envDefault:"info"`
}

func Load() (*Config, error) {
	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}
	return cfg, nil
}

func (c *Config) Validate() error {
	if c.ServerAddress == "" {
		return fmt.Errorf("SERVER_ADDRESS must not be empty")
	}
	if c.StoragePath == "" {
		return fmt.Errorf("STORAGE_PATH must not be empty")
	}
	if c.MaxUploadConn <= 0 {
		return fmt.Errorf("MAX_UPLOAD_CONN must be > 0")
	}
	if c.MaxDownloadConn <= 0 {
		return fmt.Errorf("MAX_DOWNLOAD_CONN must be > 0")
	}
	if c.MaxListConn <= 0 {
		return fmt.Errorf("MAX_LIST_CONN must be > 0")
	}
	return nil
}
