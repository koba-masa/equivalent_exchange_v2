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

## サーバー

| 機能 | URL | 備考 |
| :-- | :-- | :-- |
| APIサーバー | https://localhost:8080 |  |

```sh
make start_server
```

`GET /health` は、DBに接続できるとき 200 と `{"status":"ok"}` を返します。接続できないときは 503 を返します。ポートは環境変数 `PORT` で変更できます。

protobuf の Go コードは、buf 1.75.0 で次のコマンドから生成します。

```sh
make proto_generate
```

サンプルの Health サービスは、Gin と同じサーバーで Connect として配信します。サーバー起動後、次で呼び出せます。

```sh
curl -sk -X POST \
  https://localhost:8080/equivalentexchange.v1.HealthService/Check \
  -H 'Content-Type: application/json' \
  -d '{}'
```

応答は `{"status":"ok"}` です。

## データベース

API は Compose の PostgreSQL に接続します。`.envrc.sample` の `POSTGRES_USER`、`POSTGRES_PASSWORD`、`POSTGRES_DB`、`POSTGRES_HOST`（`localhost`）、`POSTGRES_PORT`（`5432`）を設定してください。マイグレーション用の `DATABASE_URL` も同じファイルにあります。未設定の場合、サーバーは起動しません。

```sh
docker compose up -d
make migrate_up
make start_server
```

DB が起動済みでマイグレーション済みなら、`make start_server` でサーバーを起動できます。`make migrate_down` は直近のマイグレーションを1つ戻します。マイグレーションには golang-migrate v4.20.1 を使います。`make migrate_up` がコマンドを取得します。
