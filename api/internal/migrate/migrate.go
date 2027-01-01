package migrate

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"

	apidb "github.com/koba-masa/equivalent_exchange_v2/api/db"
)

const (
	migrationsDir       = "api/db/migrations"
	migrationTimeFormat = "20060102150405"
)

func Up(databaseURL string) error {
	m, err := newMigrator(databaseURL)
	if err != nil {
		return err
	}
	defer closeMigrator(m)

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("マイグレーションの適用に失敗しました: %w", err)
	}
	return nil
}

func Down(databaseURL string, n int) error {
	if n < 1 {
		return fmt.Errorf("戻す件数は1以上を指定してください")
	}

	m, err := newMigrator(databaseURL)
	if err != nil {
		return err
	}
	defer closeMigrator(m)

	if err := m.Steps(-n); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("マイグレーションの巻き戻しに失敗しました: %w", err)
	}
	return nil
}

func Create(name string) error {
	return create(migrationsDir, name, time.Now().UTC())
}

func create(dir, name string, now time.Time) error {
	if name == "" {
		return fmt.Errorf("マイグレーション名を指定してください")
	}

	dir = filepath.Clean(dir)
	version := now.UTC().Format(migrationTimeFormat)

	matches, err := filepath.Glob(filepath.Join(dir, version+"_*.sql"))
	if err != nil {
		return fmt.Errorf("既存マイグレーションの確認に失敗しました: %w", err)
	}
	if len(matches) > 0 {
		return fmt.Errorf("同じバージョンのマイグレーションが既に存在します: %s", version)
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("マイグレーションディレクトリの作成に失敗しました: %w", err)
	}

	for _, direction := range []string{"up", "down"} {
		filename := filepath.Join(dir, fmt.Sprintf("%s_%s.%s.sql", version, name, direction))
		if err := createFile(filename); err != nil {
			return err
		}
		absPath, err := filepath.Abs(filename)
		if err != nil {
			absPath = filename
		}
		fmt.Println(absPath)
	}
	return nil
}

func createFile(filename string) error {
	f, err := os.OpenFile(filename, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o666)
	if err != nil {
		return fmt.Errorf("マイグレーションファイルの作成に失敗しました: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("マイグレーションファイルのクローズに失敗しました: %w", err)
	}
	return nil
}

func newMigrator(databaseURL string) (*migrate.Migrate, error) {
	source, err := iofs.New(apidb.Migrations, "migrations")
	if err != nil {
		return nil, fmt.Errorf("マイグレーションファイルの読み込みに失敗しました: %w", err)
	}

	migrateURL, err := toPgx5URL(databaseURL)
	if err != nil {
		_ = source.Close()
		return nil, err
	}

	m, err := migrate.NewWithSourceInstance("iofs", source, migrateURL)
	if err != nil {
		_ = source.Close()
		return nil, fmt.Errorf("マイグレーションの初期化に失敗しました: %w", err)
	}
	return m, nil
}

func toPgx5URL(databaseURL string) (string, error) {
	u, err := url.Parse(databaseURL)
	if err != nil {
		return "", fmt.Errorf("DBのURLの解析に失敗しました: %w", err)
	}
	u.Scheme = "pgx5"
	return u.String(), nil
}

func closeMigrator(m *migrate.Migrate) {
	_, _ = m.Close()
}
