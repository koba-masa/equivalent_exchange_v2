package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/koba-masa/equivalent_exchange_v2/api/internal/config"
	"github.com/koba-masa/equivalent_exchange_v2/api/internal/db"
	appserver "github.com/koba-masa/equivalent_exchange_v2/api/internal/server"
)

func NewCommand(logger *slog.Logger) *cobra.Command {
	return &cobra.Command{
		Use:   "server",
		Short: "APIサーバーを起動する",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return run(logger)
		},
	}
}

func run(logger *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("設定の読み込みに失敗しました: %w", err)
	}

	pool, err := db.Connect(context.Background(), cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("DBへの接続に失敗しました: %w", err)
	}
	defer pool.Close()

	httpServer := &http.Server{
		Addr:    cfg.Addr(),
		Handler: appserver.New(pool),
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
			return fmt.Errorf("サーバーが異常終了しました: %w", err)
		}
	case <-ctx.Done():
		logger.Info("サーバーを停止しています")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("サーバーの停止に失敗しました: %w", err)
		}
		logger.Info("サーバーを停止しました")
	}
	return nil
}
