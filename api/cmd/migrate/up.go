package migrate

import (
	"fmt"
	"log/slog"

	"github.com/spf13/cobra"

	"github.com/koba-masa/equivalent_exchange_v2/api/internal/config"
	appmigrate "github.com/koba-masa/equivalent_exchange_v2/api/internal/migrate"
)

func newUpCmd(logger *slog.Logger) *cobra.Command {
	return &cobra.Command{
		Use:   "up",
		Short: "未適用のマイグレーションを適用する",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			databaseURL, err := config.DatabaseURL()
			if err != nil {
				return fmt.Errorf("設定の読み込みに失敗しました: %w", err)
			}
			if err := appmigrate.Up(databaseURL); err != nil {
				return err
			}
			logger.Info("マイグレーションを適用しました")
			return nil
		},
	}
}
