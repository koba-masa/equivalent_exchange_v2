package server

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"github.com/gin-gonic/gin"

	equivalentexchangev1 "github.com/koba-masa/equivalent_exchange_v2/api/gen/equivalentexchange/v1"
	"github.com/koba-masa/equivalent_exchange_v2/api/gen/equivalentexchange/v1/equivalentexchangev1connect"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func TestGETHealth(t *testing.T) {
	ts := httptest.NewServer(New())
	t.Cleanup(ts.Close)

	res, err := http.Get(ts.URL + "/health")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := res.Body.Close(); err != nil {
			t.Errorf("close body: %v", err)
		}
	}()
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

func TestConnectHealthCheck(t *testing.T) {
	ts := httptest.NewServer(New())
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
	defer func() {
		if err := res.Body.Close(); err != nil {
			t.Errorf("close body: %v", err)
		}
	}()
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
