package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/koba-masa/equivalent_exchange_v2/api/internal/config"
	"github.com/koba-masa/equivalent_exchange_v2/api/internal/db"
	"github.com/koba-masa/equivalent_exchange_v2/api/internal/server"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("設定の読み込みに失敗しました", "error", err)
		os.Exit(1)
	}

	pool, err := db.Connect(context.Background(), cfg.DatabaseURL)
	if err != nil {
		logger.Error("DBへの接続に失敗しました", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	httpServer := &http.Server{
		Addr:    cfg.Addr(),
		Handler: server.New(pool),
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("サーバーを起動しました", "addr", cfg.Addr(), "development", cfg.IsDevelopment())
		if cfg.IsDevelopment() {
			errCh <- httpServer.ListenAndServeTLS(cfg.TLSCertFile(), cfg.TLSKeyFile())
			return
		}
		errCh <- httpServer.ListenAndServe()
	}()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	select {
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("サーバーが異常終了しました", "error", err)
			os.Exit(1)
		}
	case <-ctx.Done():
		logger.Info("サーバーを停止しています")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			logger.Error("サーバーの停止に失敗しました", "error", err)
			os.Exit(1)
		}
		logger.Info("サーバーを停止しました")
	}
}
