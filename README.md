# 等価交換の法則v2

## 概要

ランダムグッズの交換を自動的にマッチングするアプリです。

## 設計資料

- [docs/README.md](docs/README.md)

## 言語

| 名前 | バージョン |
| --- | --- |
| Go | 1.27.3 |

## ミドルウェア

| 名前 | バージョン |
| --- | --- |
| PostgreSQL | 18.6 |
| nginx | - |

## ランタイム・ツール

| 名前 | バージョン |
| --- | --- |
| Node.js | 26.13.0 |
| buf | 1.75.0 |
| golangci-lint | 2.16.0 |
| sqlc | 1.32.0 |

## 開発環境の準備

`.envrc.sample` をコピーし、環境変数を読み込みます。API とマイグレーションは `POSTGRES_USER`、`POSTGRES_PASSWORD`、`POSTGRES_DB`、`POSTGRES_HOST`、`POSTGRES_PORT` から DB の URL を組み立てて PostgreSQL に接続します。

```sh
cp .envrc.sample .envrc
direnv allow
```

direnv を使わない場合は、`.envrc` の内容をシェルで export してください。

PostgreSQL を起動します。

```sh
docker compose up -d
```

ツールをインストールします。

```sh
mise install
```

マイグレーションを適用します。

```sh
make migrate_up
```

マイグレーションを戻す場合。`n` を省略すると 1 件戻します。

```sh
make migrate_down
make migrate_down n=2
```

新しいマイグレーションファイルを作る場合:

```sh
make migrate_new name=xxx
```

## サーバー

| 機能 | URL | 備考 |
| :-- | :-- | :-- |
| APIサーバー | https://localhost:8080 |  |

```sh
make start_server
```

開発環境のHTTPS用証明書はリポジトリに含めません。`make start_server` を実行すると、証明書が無い場合に `tmp/certs/` へ生成されます。

API は起動時に環境変数から組み立てた URL で PostgreSQL に接続します。接続できない場合は終了します。

`GET /health` は DB に Ping します。成功時は `{"status":"ok"}` を返し、失敗時は 503 と `{"status":"unavailable"}` を返します。ポートは環境変数 `PORT` で変更できます。

protobuf の Go コードは、buf 1.75.0 で次のコマンドから生成します。

```sh
make proto_generate
```

SQL から Go のコードは、sqlc 1.32.0 で次のコマンドから生成します。クエリは `api/db/queries/` に置き、生成したコードは `api/internal/db/sqlc/` に出力します。

```sh
make sqlc_generate
```

Go の lint とフォーマットは、golangci-lint 2.16.0 で次のコマンドから実行します。

```sh
make lint
make fmt
```

サンプルの Health サービスは、Gin と同じサーバーで Connect として配信します。サーバー起動後、次で呼び出せます。

```sh
curl -sk -X POST \
  https://localhost:8080/equivalentexchange.v1.HealthService/Check \
  -H 'Content-Type: application/json' \
  -d '{}'
```

応答は `{"status":"ok"}` です。
