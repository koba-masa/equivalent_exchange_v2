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

## サーバー

| 機能 | URL | 備考 |
| :-- | :-- | :-- |
| APIサーバー | https://localhost:8080 |  |

```sh
make start_server
```

開発環境のHTTPS用証明書はリポジトリに含めません。`make start_server` を実行すると、証明書が無い場合に `tmp/certs/` へ生成されます。

`GET /health` が `{"status":"ok"}` を返します。ポートは環境変数 `PORT` で変更できます。

protobuf の Go コードは、buf 1.75.0 で次のコマンドから生成します。

```sh
make proto_generate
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
