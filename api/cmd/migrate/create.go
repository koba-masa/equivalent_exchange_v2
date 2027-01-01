package migrate

import (
	"log/slog"

	"github.com/spf13/cobra"

	appmigrate "github.com/koba-masa/equivalent_exchange_v2/api/internal/migrate"
)

func newCreateCmd(logger *slog.Logger) *cobra.Command {
	return &cobra.Command{
		Use:   "create <name>",
		Short: "マイグレーションファイルを作成する",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := appmigrate.Create(args[0]); err != nil {
				return err
			}
			logger.Info("マイグレーションファイルを作成しました", "name", args[0])
			return nil
		},
	}
}
