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
| PostgreSQL | 19.0 |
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

`GET /health` が `{"status":"ok"}` を返します。ポートは環境変数 `PORT` で変更できます。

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

Docker Compose で PostgreSQL 19.0 を起動します。`.envrc.sample` の値はローカル開発用のダミーです。

```sh
cp .envrc.sample .envrc
direnv allow
make db_up
```

接続確認:

```sh
make db_psql
```

```sql
SELECT version();
```

データは名前付きボリューム `postgres_data` に保存します。PostgreSQL 18 以降の公式イメージに合わせ、ボリュームは `/var/lib/postgresql` にマウントしています。`make db_down` で停止してもデータは残ります。
