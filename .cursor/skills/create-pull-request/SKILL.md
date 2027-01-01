---
name: create-pull-request
description: PRを作成するときに使う。作成前の確認、本文の書き方、リンクしたIssueのラベル付与を行う
---

# PRを作成する

PRを作成するときにこの手順に従う。タイトルと本文は日本語で書く。`.github/PULL_REQUEST_TEMPLATE.md` は変更しない。

取得・作成・ラベル付与は、その環境で使える手段で行う。`gh` が使えない環境もある。例: `gh issue view <番号> --json labels`、`gh pr create --label`、`gh pr edit --add-label`

## 手順

1. PRを作る前に、変更内容に応じて次を実行し、通ることを確認する。失敗したままPRを作らない。
   - Go のコードを変えたとき: `make lint` と `go test ./api/...`
   - proto を変えたとき: `make proto`。生成物に未コミットの差分が残っていないことも確認する。
2. 本文は `.github/PULL_REQUEST_TEMPLATE.md` の形で書く。
   - 「チケット / ISSUES」にリンクするIssue番号を書く。新しく書くときは `Closes #<番号>` を使う。`Fixes #<番号>` / `Resolves #<番号>` でもよい。
   - 「テスト」に、実際に行った確認を書く。
3. リンクしたIssueがあるとき、そのIssueのラベルを取得する。名前が `type` で始まらないラベルをPRに付ける。すでにあるラベルは消さない（追加のみ）。
4. リンクするIssueが無いときは、ラベルを付けない。
5. ラベルを付けられなかったとき（権限がない、手段がないなど）は、PR本文の「備考」に付けるはずだったラベル名を書く。黙って省略しない。
6. PRを作成する。
