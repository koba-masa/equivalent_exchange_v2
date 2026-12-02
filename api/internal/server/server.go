package server

import (
	"net/http"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/koba-masa/equivalent_exchange_v2/api/gen/equivalentexchange/v1/equivalentexchangev1connect"
	"github.com/koba-masa/equivalent_exchange_v2/api/internal/handler"
)

func New(pool *pgxpool.Pool) http.Handler {
	engine := gin.New()
	engine.Use(gin.Logger(), gin.Recovery())
	engine.GET("/health", handler.Health(pool))

	rpc := connect.NewServer()
	equivalentexchangev1connect.RegisterHealthServiceHandler(rpc, handler.HealthService{})

	mux := http.NewServeMux()
	connecthttp.Mount(mux, rpc)
	mux.Handle("/", engine)
	return mux
}
