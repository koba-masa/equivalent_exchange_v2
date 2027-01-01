package config

import (
	"net/url"
	"strings"
	"testing"
)

func setDBEnv(t *testing.T) {
	t.Helper()
	t.Setenv("POSTGRES_USER", "equivalent_exchange")
	t.Setenv("POSTGRES_PASSWORD", "ee123")
	t.Setenv("POSTGRES_DB", "equivalent_exchange")
	t.Setenv("POSTGRES_HOST", "localhost")
	t.Setenv("POSTGRES_PORT", "5432")
}

func TestDatabaseURL(t *testing.T) {
	setDBEnv(t)

	got, err := DatabaseURL()
	if err != nil {
		t.Fatal(err)
	}
	want := "postgres://equivalent_exchange:ee123@localhost:5432/equivalent_exchange?sslmode=disable"
	if got != want {
		t.Fatalf("DatabaseURL() = %q, want %q", got, want)
	}
}

func TestDatabaseURLPasswordWithSymbols(t *testing.T) {
	setDBEnv(t)
	password := "p@ss:w/ord?#% x"
	t.Setenv("POSTGRES_PASSWORD", password)

	got, err := DatabaseURL()
	if err != nil {
		t.Fatal(err)
	}

	parsed, err := url.Parse(got)
	if err != nil {
		t.Fatalf("組み立てたURLを解析できません: %v", err)
	}
	gotPassword, ok := parsed.User.Password()
	if !ok {
		t.Fatal("パスワードが含まれていません")
	}
	if gotPassword != password {
		t.Fatalf("password = %q, want %q", gotPassword, password)
	}
	if parsed.User.Username() != "equivalent_exchange" {
		t.Fatalf("user = %q", parsed.User.Username())
	}
	if parsed.Host != "localhost:5432" {
		t.Fatalf("host = %q", parsed.Host)
	}
	if parsed.Path != "/equivalent_exchange" {
		t.Fatalf("path = %q", parsed.Path)
	}
	if parsed.Query().Get("sslmode") != "disable" {
		t.Fatalf("sslmode = %q", parsed.Query().Get("sslmode"))
	}
	if strings.Contains(got, password) {
		t.Fatalf("記号を含むパスワードがURLにそのまま含まれています: %s", got)
	}
}

func TestDatabaseURLMissingEnv(t *testing.T) {
	keys := []string{"POSTGRES_USER", "POSTGRES_PASSWORD", "POSTGRES_DB", "POSTGRES_HOST", "POSTGRES_PORT"}
	for _, missing := range keys {
		t.Run(missing, func(t *testing.T) {
			setDBEnv(t)
			t.Setenv(missing, "")

			_, err := DatabaseURL()
			if err == nil {
				t.Fatal("環境変数が不足しているため、エラーを期待しています")
			}
			want := missing + " が設定されていません"
			if err.Error() != want {
				t.Fatalf("error = %q, want %q", err.Error(), want)
			}
		})
	}
}

func TestLoadDoesNotRequireDatabaseURLEnv(t *testing.T) {
	setDBEnv(t)
	t.Setenv("PORT", "8080")
	t.Setenv("APP_ENV", "development")
	t.Setenv("DATABASE_URL", "")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != "8080" {
		t.Fatalf("Port = %q", cfg.Port)
	}
	if cfg.DatabaseURL == "" {
		t.Fatal("DatabaseURL が空です")
	}
}

func TestLoadRequiresPort(t *testing.T) {
	setDBEnv(t)
	t.Setenv("PORT", "")

	_, err := Load()
	if err == nil {
		t.Fatal("PORT が未設定のため、エラーを期待しています")
	}
	if err.Error() != "PORT が設定されていません" {
		t.Fatalf("error = %q", err.Error())
	}
}
