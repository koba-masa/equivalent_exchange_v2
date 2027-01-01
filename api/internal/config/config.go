package config

import (
	"fmt"
	"os"
)

const (
	developmentCertFile = "tmp/certs/development.crt"
	developmentKeyFile  = "tmp/certs/development.key"
)

type Config struct {
	Port        string
	AppEnv      string
	DatabaseURL string
}

func Load() (Config, error) {
	port := os.Getenv("PORT")
	if port == "" {
		return Config{}, fmt.Errorf("PORT が設定されていません")
	}
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL が設定されていません")
	}
	return Config{
		Port:        port,
		AppEnv:      os.Getenv("APP_ENV"),
		DatabaseURL: databaseURL,
	}, nil
}

func (c Config) Addr() string {
	return ":" + c.Port
}

func (c Config) IsDevelopment() bool {
	return c.AppEnv == "development"
}

func (c Config) TLSCertFile() string {
	return developmentCertFile
}

func (c Config) TLSKeyFile() string {
	return developmentKeyFile
}
