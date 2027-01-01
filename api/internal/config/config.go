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
	databaseURL, err := DatabaseURL()
	if err != nil {
		return Config{}, err
	}
	return Config{
		Port:        port,
		AppEnv:      os.Getenv("APP_ENV"),
		DatabaseURL: databaseURL,
	}, nil
}

func DatabaseURL() (string, error) {
	user, err := requireEnv("POSTGRES_USER")
	if err != nil {
		return "", err
	}
	password, err := requireEnv("POSTGRES_PASSWORD")
	if err != nil {
		return "", err
	}
	dbName, err := requireEnv("POSTGRES_DB")
	if err != nil {
		return "", err
	}
	host, err := requireEnv("POSTGRES_HOST")
	if err != nil {
		return "", err
	}
	port, err := requireEnv("POSTGRES_PORT")
	if err != nil {
		return "", err
	}

	u := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(user, password),
		Host:   net.JoinHostPort(host, port),
		Path:   "/" + dbName,
	}
	q := u.Query()
	q.Set("sslmode", "disable")
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func requireEnv(name string) (string, error) {
	value := os.Getenv(name)
	if value == "" {
		return "", fmt.Errorf("%s が設定されていません", name)
	}
	return value, nil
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
