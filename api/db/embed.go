package db

import "embed"

// Migrations は api/db/migrations のSQLファイルです。
//
//go:embed migrations/*.sql
var Migrations embed.FS
