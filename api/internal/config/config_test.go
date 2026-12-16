package config

import "testing"

func TestLoadDatabaseURL(t *testing.T) {
	t.Setenv("PORT", "8080")
	t.Setenv("POSTGRES_USER", "equivalent_exchange")
	t.Setenv("POSTGRES_PASSWORD", "ee123")
	t.Setenv("POSTGRES_DB", "equivalent_exchange")
	t.Setenv("POSTGRES_HOST", "localhost")
	t.Setenv("POSTGRES_PORT", "5432")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	const want = "postgres://equivalent_exchange:ee123@localhost:5432/equivalent_exchange?sslmode=disable"
	if cfg.DatabaseURL != want {
		t.Fatalf("DatabaseURL = %s", cfg.DatabaseURL)
	}
}

func TestLoadDatabaseURLEncodesPassword(t *testing.T) {
	t.Setenv("PORT", "8080")
	t.Setenv("POSTGRES_USER", "equivalent_exchange")
	t.Setenv("POSTGRES_PASSWORD", "p@ss")
	t.Setenv("POSTGRES_DB", "equivalent_exchange")
	t.Setenv("POSTGRES_HOST", "localhost")
	t.Setenv("POSTGRES_PORT", "5432")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	const want = "postgres://equivalent_exchange:p%40ss@localhost:5432/equivalent_exchange?sslmode=disable"
	if cfg.DatabaseURL != want {
		t.Fatalf("DatabaseURL = %s", cfg.DatabaseURL)
	}
}

func TestLoadMissingEnv(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		wantErr string
	}{
		{
			name: "port",
			env: map[string]string{
				"PORT":              "",
				"POSTGRES_USER":     "equivalent_exchange",
				"POSTGRES_PASSWORD": "ee123",
				"POSTGRES_DB":       "equivalent_exchange",
				"POSTGRES_HOST":     "localhost",
				"POSTGRES_PORT":     "5432",
			},
			wantErr: "PORT が設定されていません",
		},
		{
			name: "postgres host",
			env: map[string]string{
				"PORT":              "8080",
				"POSTGRES_USER":     "equivalent_exchange",
				"POSTGRES_PASSWORD": "ee123",
				"POSTGRES_DB":       "equivalent_exchange",
				"POSTGRES_HOST":     "",
				"POSTGRES_PORT":     "5432",
			},
			wantErr: "POSTGRES_HOST が設定されていません",
		},
		{
			name: "postgres port",
			env: map[string]string{
				"PORT":              "8080",
				"POSTGRES_USER":     "equivalent_exchange",
				"POSTGRES_PASSWORD": "ee123",
				"POSTGRES_DB":       "equivalent_exchange",
				"POSTGRES_HOST":     "localhost",
				"POSTGRES_PORT":     "",
			},
			wantErr: "POSTGRES_PORT が設定されていません",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for key, value := range tt.env {
				t.Setenv(key, value)
			}
			_, err := Load()
			if err == nil {
				t.Fatal("error = nil")
			}
			if err.Error() != tt.wantErr {
				t.Fatalf("error = %q", err.Error())
			}
		})
	}
}
