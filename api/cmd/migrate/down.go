package migrate

import (
	"fmt"
	"log/slog"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/koba-masa/equivalent_exchange_v2/api/internal/config"
	appmigrate "github.com/koba-masa/equivalent_exchange_v2/api/internal/migrate"
)

func newDownCmd(logger *slog.Logger) *cobra.Command {
	return &cobra.Command{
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
			if err := appmigrate.Down(databaseURL, n); err != nil {
				return err
			}
			logger.Info("マイグレーションを戻しました", "n", n)
			return nil
		},
	}
}
