# 課題15: CI/CD とリリース

**週15** / 実装場所: `starter/ci/ci.yml`

## 1. 課題の目的

自分の手で GitHub Actions のワークフローを書き、**品質ゲート**(通らなければ PR をマージできない検査)を組む。
あわせて、Go のアプリを**配る形**(単一バイナリ・クロスコンパイル)にし、**プロファイリング**でボトルネックを探す方法を学ぶ。

## 2. 学習する概念

GitHub Actions(トリガー・job・step・`permissions`・`concurrency`・`timeout-minutes`)/ Action の SHA 固定 / `persist-credentials: false` / スクリプトインジェクション /
`pull_request_target` の危険 / `setup-go` の `go-version-file` とキャッシュ / Go の品質ゲート(`gofmt -l`・`go vet`・golangci-lint・`go test -race`・`go mod tidy -diff`・`go mod verify`・govulncheck)/
`go.mod` の `tool` ディレクティブ(Go 1.24)/ `go build -trimpath -ldflags` / `GOOS`・`GOARCH`・`CGO_ENABLED=0` / `net/http/pprof`・`go tool pprof`

## 3. 背景知識

**Go の品質ゲート**

| 検査 | コマンド | 何を防ぐ |
|---|---|---|
| フォーマット | `gofmt -l .`(出力があれば失敗) | 書き方の揺れ。Go は書式が1つに決まっている |
| 静的検査 | `go vet ./...` | Printf の引数の誤り・Mutex のコピー・到達しないコードなど |
| Lint | `golangci-lint run` | errcheck・staticcheck・gosec など多数のリンターをまとめて実行 |
| テスト | `go test -race ./...` | 回帰とデータ競合 |
| 依存の整合性 | `go mod tidy -diff`・`go mod verify` | go.mod と実際の import の食い違い・ダウンロードしたモジュールの改ざん |
| 脆弱性 | `govulncheck ./...` | 呼ばれるコードの既知の脆弱性 |

**ツールのバージョンを固定する**: Go 1.24 から、`go.mod` に `tool` ディレクティブで開発用ツールを書ける。

```bash
go get -tool golang.org/x/vuln/cmd/govulncheck@v1.10.0   # go.mod に tool 行が足される
go tool govulncheck ./...                                  # 固定したバージョンで実行
```

(golangci-lint は依存が多く、プロジェクトの依存とぶつかるので、公式の Action かバイナリで入れることが推奨されている)

**ワークフローのセキュリティ**

- `permissions` を最小に(トップレベルは `{}`、job ごとに `contents: read` など)
- Action は**タグではなく 40桁のコミット SHA** で固定する(タグは付け替えられる)。`# v7.0.1` とコメントで版を書き、Dependabot に更新させる
- `actions/checkout` は `persist-credentials: false`(後のステップにトークンを残さない)
- `run:` の中に `${{ github.event.pull_request.title }}` などを直接書かない(スクリプトインジェクション)。`env:` で渡す
- `pull_request_target` は fork の PR でも書き込み権限・秘密を持って動くので、使わない

**単一バイナリとクロスコンパイル**: Go は依存をすべて1つの実行ファイルにまとめる。cgo を使わなければ(このプロジェクトは `modernc.org/sqlite` なので使わない)、
`GOOS`・`GOARCH` を変えるだけで、他の OS・CPU 向けにビルドできる。

```bash
cd reference
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags "-s -w -X main.version=v1.0.0" -o server ./cmd/server
./server -version   # (その OS の上で)
```

- `-trimpath`: バイナリに手元のパス(ユーザー名を含むことがある)を残さない
- `-ldflags "-X main.version=..."`: ビルド時に変数の値を埋め込む

**プロファイリング**: `net/http/pprof` を import すると、`/debug/pprof/` で CPU・メモリ・goroutine のプロファイルを取れる。
**ループバックだけ・別のポート**で公開すること(本番の API と同じポートに出すと、内部情報が漏れる)。

```bash
go tool pprof -http=:0 http://127.0.0.1:6060/debug/pprof/profile?seconds=10   # フレームグラフで見る
go test -cpuprofile cpu.out -bench . ./internal/domain && go tool pprof -http=:0 cpu.out
```

## 4. 実装する機能

`starter/ci/ci.yml` を、検査(`go run ./scripts/exercise 15`)の指摘がなくなるまで直す。
次に、自分のリポジトリ(テンプレートから払い出したもの)の `.github/workflows/learner-ci.yml` として置き、PR で実際に動かす。

- わざと `gofmt` されていないコードや、失敗するテストを入れた PR を作り、**ゲートが効く**ことを確かめる
- [GitHub 側の設定](../github-settings.md)で、このワークフローを必須のチェック(Ruleset)にする

## 5. 実装対象ファイル

`starter/ci/ci.yml`

## 6. 受け入れ条件

`go run ./scripts/exercise 15` が合格。PR でワークフローが動き、失敗させるとマージできないこと。

検査は文字列のパターンで行う簡易なもの。**合格しても、実際に PR で動くことを必ず確かめる**こと。

## 7. テスト方法

```bash
go run ./scripts/exercise 15
gh api repos/actions/checkout/releases/latest -q .tag_name                 # 最新のタグ
gh api repos/actions/checkout/commits/<タグ> -q .sha                        # そのコミットの SHA
```

## 8. 段階的なヒント

<details><summary>ヒント1</summary>

このリポジトリの `.github/workflows/ci.yml` が完成形の例(`go run ./scripts/exercise 15 -reference` で同じ検査に合格する)。まず自分で書いてから読み比べること。
</details>

<details><summary>ヒント2</summary>

starter のモジュールは `starter/` にあるので、`working-directory: starter` を使うか、`cd starter && ...` で実行する。
`setup-go` の `go-version-file` は `starter/go.mod`、`cache-dependency-path` は `starter/go.sum`。
</details>

## 9. 発展課題

- `reference/` に `net/http/pprof` を足し(ループバックの別ポート)、負荷をかけてプロファイルを取る。何に時間を使っている?
- タグを push したら、各 OS 向けのバイナリを GitHub Release に添付するワークフローを書く(`permissions: contents: write` が必要なのはその job だけ)
- コンテナイメージを作る(`FROM scratch` か distroless)。cgo を使わないので、何も足さずに動く?
- SBOM(`go version -m ./server` で埋め込まれた依存を見る)と、`actions/attest-build-provenance` による来歴の証明

## 10. 完了後に理解しておくべきこと

1. `permissions` を最小にする理由は?
2. Action をタグではなく SHA で固定する理由は?
3. `pull_request_target` が危険な理由は?
4. cgo を使わないことで、配布の何が楽になる?
5. `-trimpath` を付けないと、何が残る?
