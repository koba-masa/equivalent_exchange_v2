package db

import (
	"context"
	"testing"

	"github.com/koba-masa/equivalent_exchange_v2/api/internal/config"
	"github.com/koba-masa/equivalent_exchange_v2/api/internal/db/sqlc"
)

func TestGenRandomUUID(t *testing.T) {
	databaseURL, err := config.DatabaseURL()
	if err != nil {
		t.Skipf("POSTGRES_USER、POSTGRES_PASSWORD、POSTGRES_DB、POSTGRES_HOST、POSTGRES_PORT が揃っていないため、生成コードのDBテストをスキップします: %v", err)
	}

	ctx := context.Background()
	pool, err := Connect(ctx, databaseURL)
	if err != nil {
		t.Fatalf("PostgreSQL に接続できません: %v", err)
	}
	t.Cleanup(pool.Close)

	got, err := sqlc.New(pool).GenRandomUUID(ctx)
	if err != nil {
		t.Fatalf("GenRandomUUID の実行に失敗しました: %v", err)
	}
	if !got.Valid {
		t.Fatal("gen_random_uuid() の結果が NULL のため、有効な UUID を期待しています")
	}
}
