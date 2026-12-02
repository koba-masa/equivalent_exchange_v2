package config

import (
	"fmt"
	"net"
	"net/url"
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
	databaseURL, err := databaseURLFromEnv()
	if err != nil {
		return Config{}, err
	}
	return Config{
		Port:        port,
		AppEnv:      os.Getenv("APP_ENV"),
		DatabaseURL: databaseURL,
	}, nil
}

func databaseURLFromEnv() (string, error) {
	user := os.Getenv("POSTGRES_USER")
	if user == "" {
		return "", fmt.Errorf("POSTGRES_USER が設定されていません")
	}
	password := os.Getenv("POSTGRES_PASSWORD")
	if password == "" {
		return "", fmt.Errorf("POSTGRES_PASSWORD が設定されていません")
	}
	dbName := os.Getenv("POSTGRES_DB")
	if dbName == "" {
		return "", fmt.Errorf("POSTGRES_DB が設定されていません")
	}
	host := os.Getenv("POSTGRES_HOST")
	if host == "" {
		return "", fmt.Errorf("POSTGRES_HOST が設定されていません")
	}
	port := os.Getenv("POSTGRES_PORT")
	if port == "" {
		return "", fmt.Errorf("POSTGRES_PORT が設定されていません")
	}

	dsn := &url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(user, password),
		Host:     net.JoinHostPort(host, port),
		Path:     "/" + dbName,
		RawQuery: "sslmode=disable",
	}
	return dsn.String(), nil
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
