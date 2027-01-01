package migrate

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	apidb "github.com/koba-masa/equivalent_exchange_v2/api/db"
)

func TestCreateWritesTimestampedFiles(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 31, 13, 49, 19, 0, time.UTC)

	if err := create(dir, "enable_pgcrypto", now); err != nil {
		t.Fatal(err)
	}

	for _, direction := range []string{"up", "down"} {
		name := "20261231134919_enable_pgcrypto." + direction + ".sql"
		path := filepath.Join(dir, name)
		info, err := os.Stat(path)
		if err != nil {
			t.Fatalf("%s が作成されていません: %v", name, err)
		}
		if info.Size() != 0 {
			t.Fatalf("%s は空ファイルであることを期待しています", name)
		}
	}
}

func TestCreateRejectsEmptyName(t *testing.T) {
	if err := create(t.TempDir(), "", time.Now().UTC()); err == nil {
		t.Fatal("マイグレーション名が空のため、エラーを期待しています")
	}
}

func TestEmbeddedMigrationsIncludeExistingFiles(t *testing.T) {
	for _, name := range []string{
		"migrations/20261231134919_enable_pgcrypto.up.sql",
		"migrations/20261231134919_enable_pgcrypto.down.sql",
	} {
		if _, err := apidb.Migrations.ReadFile(name); err != nil {
			t.Fatalf("%s が埋め込まれていません: %v", name, err)
		}
	}
}

func TestToPgx5URL(t *testing.T) {
	got, err := toPgx5URL("postgres://user:p%40ss@localhost:5432/db?sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	want := "pgx5://user:p%40ss@localhost:5432/db?sslmode=disable"
	if got != want {
		t.Fatalf("toPgx5URL() = %q, want %q", got, want)
	}
}
