package config

import (
	"fmt"
	"os"
)

type Config struct {
	YDBEndpoint string
	YDBDatabase string
	AppVersion  string
	Port        string
}

func Load() (Config, error) {
	cfg := Config{
		YDBEndpoint: os.Getenv("YDB_ENDPOINT"),
		YDBDatabase: os.Getenv("YDB_DATABASE"),
		AppVersion:  os.Getenv("APP_VERSION"),
		Port:        os.Getenv("PORT"),
	}
	if cfg.YDBEndpoint == "" {
		return Config{}, fmt.Errorf("YDB_ENDPOINT is required")
	}
	if cfg.YDBDatabase == "" {
		return Config{}, fmt.Errorf("YDB_DATABASE is required")
	}
	if cfg.Port == "" {
		cfg.Port = "8080"
	}
	return cfg, nil
}
