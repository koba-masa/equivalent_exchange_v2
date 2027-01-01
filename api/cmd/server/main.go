package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/koba-masa/equivalent_exchange_v2/api/internal/config"
	"github.com/koba-masa/equivalent_exchange_v2/api/internal/db"
	"github.com/koba-masa/equivalent_exchange_v2/api/internal/migrate"
	"github.com/koba-masa/equivalent_exchange_v2/api/internal/server"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	if err := newRootCmd(logger).Execute(); err != nil {
		logger.Error("コマンドの実行に失敗しました", "error", err)
		os.Exit(1)
	}
}

func newRootCmd(logger *slog.Logger) *cobra.Command {
	cmd := &cobra.Command{
		Use:           "server",
		Short:         "APIサーバーとマイグレーションを実行する",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	cmd.AddCommand(newServeCmd(logger), newMigrateCmd(logger))
	return cmd
}

func newServeCmd(logger *slog.Logger) *cobra.Command {
	return &cobra.Command{
		Use:   "serve",
		Short: "APIサーバーを起動する",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runServe(logger)
		},
	}
}

func newMigrateCmd(logger *slog.Logger) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "migrate",
		Short: "マイグレーションを実行する",
	}

	cmd.AddCommand(&cobra.Command{
		Use:   "up",
		Short: "未適用のマイグレーションを適用する",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			databaseURL, err := config.DatabaseURL()
			if err != nil {
				return fmt.Errorf("設定の読み込みに失敗しました: %w", err)
			}
			if err := migrate.Up(databaseURL); err != nil {
				return err
			}
			logger.Info("マイグレーションを適用しました")
			return nil
		},
	})

	cmd.AddCommand(&cobra.Command{
		Use:   "down [n]",
		Short: "マイグレーションを戻す",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			n := 1
			if len(args) == 1 {
				parsed, err := strconv.Atoi(args[0])
				if err != nil {
					return fmt.Errorf("戻す件数は整数で指定してください")
				}
				n = parsed
			}

			databaseURL, err := config.DatabaseURL()
			if err != nil {
				return fmt.Errorf("設定の読み込みに失敗しました: %w", err)
			}
			if err := migrate.Down(databaseURL, n); err != nil {
				return err
			}
			logger.Info("マイグレーションを戻しました", "n", n)
			return nil
		},
	})

	cmd.AddCommand(&cobra.Command{
		Use:   "create <name>",
		Short: "マイグレーションファイルを作成する",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := migrate.Create(args[0]); err != nil {
				return err
			}
			logger.Info("マイグレーションファイルを作成しました", "name", args[0])
			return nil
		},
	})

	return cmd
}

func runServe(logger *slog.Logger) error {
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
