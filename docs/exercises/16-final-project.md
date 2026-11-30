# 課題16: 最終課題(レビュー・品質改善・実 API テスト)

**週15〜** / 実装場所: 自分の starter 全体

## 1. 課題の目的

作ったものを**自分でレビュー**し、完成形と読み比べ、設計の意図とトレードオフを**説明できる**ようにする。
最後に、**本物の GitHub** で動かして確かめる。

## 2. やること

### 2.1 全部の検査を通す

```bash
go run ./scripts/exercise                    # すべて ✅
go tool govulncheck -C starter ./...         # 依存の脆弱性(ルートの go.mod で固定した govulncheck を使う)
cd starter && gofmt -l . && go vet ./... && go test -race ./... && golangci-lint run ./...
```

### 2.2 読み比べ

自分の `starter/` と `reference/` を**パッケージごとに**読み比べ、違いと理由を書く(`diff -ru reference/internal starter/internal`)。
「どちらが良いか」ではなく、「なぜそう書いたか」「どんな場合にどちらが良いか」を書くこと。

### 2.3 セルフレビューのチェックリスト

**正しさ**
- [ ] エラーを無視していない(`_ =` で捨てるなら、理由がコメントにある)
- [ ] エラーは `%w` でラップし、`errors.Is` / `errors.As` で判定している(`==` や型アサーションでない)
- [ ] すべての goroutine に「終わり方」がある(ctx・channel の close・WaitGroup)
- [ ] ctx を第1引数で受け取り、下に渡している。構造体に保存していない
- [ ] `defer` で資源を閉じている(`rows.Close`・`resp.Body.Close`・`tx.Rollback`・`timer.Stop`)
- [ ] 共有の状態はロックで守っている(`go test -race` が通る)
- [ ] スライス・マップを返すとき、呼び出し側と共有してよいかを考えている

**設計**
- [ ] パッケージの依存の向きが [アーキテクチャ](../architecture.md) のとおり
- [ ] インターフェースは使う側にあり、小さい
- [ ] ハンドラにビジネスロジックが無い
- [ ] 具体的な実装を作るのは `internal/app` だけ

**セキュリティ**
- [ ] 入力はすべて検証している(ボディ・ヘッダ・クエリ・パスの変数・環境変数)
- [ ] 利用者に返すエラーに内部情報が無い
- [ ] ログに秘密が出ない(トークンを渡して確かめる)
- [ ] SQL はプレースホルダだけ
- [ ] サーバーのタイムアウトがある・ループバックにだけバインドしている

**テスト**
- [ ] 異常系(認証エラー・タイムアウト・レート制限・DB の失敗・重複)にテストがある
- [ ] テストが実装の内部に依存しすぎていない

### 2.4 実 API テスト(任意・注意して行う)

本物の GitHub にリポジトリを作る。**専用のテスト用 Organization(またはアカウント)と、権限を絞ったトークン**を使うこと。

1. テスト用の Organization を作る(無料)
2. Fine-grained personal access token を作る: Resource owner = テスト用 Organization、Repository access = All repositories、
   Permissions = **Administration: Read and write**(作成)と **Metadata: Read-only**。有効期限は短く(7日など)
3. トークンは `.env`(コミットされない)にだけ書く

```bash
cp .env.example .env    # GITHUB_CLIENT=github と GITHUB_TOKEN を設定
cd starter && set -a && . ../.env && set +a && go run ./cmd/server
curl -s -X POST http://127.0.0.1:3000/v1/repository-requests -H 'Content-Type: application/json' -H "Idempotency-Key: $(uuidgen)" \
  -d '{"owner":"<テスト用Org>","ownerType":"organization","name":"forge-live-test-1","visibility":"private","topics":["test"]}'
```

- 同じキーで再送して、二重に作られないこと
- トークンを無効にして、GITHUB_AUTH_FAILED(502)になること
- ログ(標準出力)にトークンが出ていないこと
- 終わったら、作ったリポジトリとトークンを削除する

### 2.5 ふりかえり

[学習ロードマップの最終確認](../learning-roadmap.md#最終確認全課題の後)の問いに、何も見ずに答える(声に出して・文章で)。

## 3. 発展課題

[発展課題](../advanced-topics.md)
