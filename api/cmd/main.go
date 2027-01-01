package main

import (
	"log/slog"
	"os"

	"github.com/spf13/cobra"

	"github.com/koba-masa/equivalent_exchange_v2/api/cmd/migrate"
	"github.com/koba-masa/equivalent_exchange_v2/api/cmd/server"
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
		Use:           "main.go",
		Short:         "APIサーバーとマイグレーションを実行する",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	cmd.AddCommand(server.NewCommand(logger), migrate.NewCommand(logger))
	return cmd
}
