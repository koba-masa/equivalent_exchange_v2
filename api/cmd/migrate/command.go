package migrate

import (
	"log/slog"

	"github.com/spf13/cobra"
)

func NewCommand(logger *slog.Logger) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "migrate",
		Short: "マイグレーションを実行する",
	}
	cmd.AddCommand(newUpCmd(logger), newDownCmd(logger), newCreateCmd(logger))
	return cmd
}
