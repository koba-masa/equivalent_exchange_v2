package server

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	equivalentexchangev1 "github.com/koba-masa/equivalent_exchange_v2/api/gen/equivalentexchange/v1"
	"github.com/koba-masa/equivalent_exchange_v2/api/gen/equivalentexchange/v1/equivalentexchangev1connect"
	"github.com/koba-masa/equivalent_exchange_v2/api/internal/config"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func TestGETHealthOK(t *testing.T) {
	pool := openDatabase(t)
	ts := httptest.NewServer(New(pool))
	t.Cleanup(ts.Close)

	res, err := http.Get(ts.URL + "/health")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", res.StatusCode)
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != `{"status":"ok"}` {
		t.Fatalf("body = %s", body)
	}
}

func TestGETHealthUnavailable(t *testing.T) {
	pool := openPool(t, "postgres://equivalent_exchange:ee123@127.0.0.1:1/equivalent_exchange?sslmode=disable")
	ts := httptest.NewServer(New(pool))
	t.Cleanup(ts.Close)

	res, err := http.Get(ts.URL + "/health")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("status = %d", res.StatusCode)
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != `{"status":"unavailable"}` {
		t.Fatalf("body = %s", body)
	}
}

func TestPgcryptoEnabled(t *testing.T) {
	pool := openDatabase(t)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	var name string
	if err := pool.QueryRow(ctx, "SELECT extname FROM pg_extension WHERE extname = 'pgcrypto'").Scan(&name); err != nil {
		t.Fatal(err)
	}
	if name != "pgcrypto" {
		t.Fatalf("extname = %s", name)
	}
}

func TestConnectHealthCheck(t *testing.T) {
	pool := openPool(t, "postgres://equivalent_exchange:ee123@127.0.0.1:1/equivalent_exchange?sslmode=disable")
	ts := httptest.NewServer(New(pool))
	t.Cleanup(ts.Close)

	req, err := http.NewRequest(http.MethodPost, ts.URL+"/equivalentexchange.v1.HealthService/Check", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(res.Body)
		t.Fatalf("status = %d body = %s", res.StatusCode, body)
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != `{"status":"ok"}` {
		t.Fatalf("body = %s", body)
	}

	client := equivalentexchangev1connect.NewHealthServiceClient(
		connect.NewClient(connecthttp.NewTransport(ts.Client(), ts.URL)),
	)
	got, err := client.Check(context.Background(), &equivalentexchangev1.CheckRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if got.GetStatus() != "ok" {
		t.Fatalf("status = %q", got.GetStatus())
	}
}

func openDatabase(t *testing.T) *pgxpool.Pool {
	t.Helper()
	t.Setenv("PORT", "8080")
	setDefaultEnv(t, "POSTGRES_USER", "equivalent_exchange")
	setDefaultEnv(t, "POSTGRES_PASSWORD", "ee123")
	setDefaultEnv(t, "POSTGRES_DB", "equivalent_exchange")
	setDefaultEnv(t, "POSTGRES_HOST", "localhost")
	setDefaultEnv(t, "POSTGRES_PORT", "5432")

	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	pool := openPool(t, cfg.DatabaseURL)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := pool.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	return pool
}

func openPool(t *testing.T, databaseURL string) *pgxpool.Pool {
	t.Helper()
	pool, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func setDefaultEnv(t *testing.T, key string, value string) {
	t.Helper()
	if os.Getenv(key) == "" {
		t.Setenv(key, value)
	}
}
