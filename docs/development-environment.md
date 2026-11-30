# 開発環境

## 必要なもの

| もの | バージョン | 備考 |
|---|---|---|
| Go | 1.27 以上 | `go.mod` に `toolchain go1.27.4` があるので、それより古い Go(1.21 以上)でも、初回に 1.27.4 が自動でダウンロードされる(`GOTOOLCHAIN=auto` の既定の動作) |
| Git・GitHub CLI(`gh`) | 最近のもの | テンプレートの払い出し・PR |
| C コンパイラ(任意) | | `go test -race` に必要(macOS は Xcode Command Line Tools、Linux は gcc)。無ければ `-norace` |
| golangci-lint(任意) | v2.15.0 | 課題14・15。[公式の手順](https://golangci-lint.run/welcome/install/)で入れる |
| エディタ | | VS Code + Go 拡張(gopls)など |

Docker・データベースのサーバー・クラウドのアカウントは不要。SQLite のドライバ(`modernc.org/sqlite`)は純粋な Go なので、C コンパイラも要らない。

## 確認

```bash
go version                         # 1.27.x(toolchain で自動的に切り替わる)
go run ./scripts/exercise -verify  # 完成形ですべての課題が通る
go run ./scripts/exercise          # 自分の進捗
```

## モジュールの構成

このリポジトリには複数の Go モジュールがある。`go` コマンドは、**カレントディレクトリから上にたどって最初に見つかった `go.mod`** のモジュールとして動く。

| ディレクトリ | モジュール | 用途 |
|---|---|---|
| `/` | `github.com/heyshi-organization/forge-yourself-by-golang` | `scripts/` のツール。リポジトリのルートで `go run ./scripts/...` |
| `reference/` | `example.com/rps` | 完成形 |
| `starter/` | `example.com/rps`(同じ名前) | 学習者のコード。`cd starter` してから `go test ./...` など |
| `exercises/` | (区切りのためだけ) | 受け入れテスト。単体ではビルドしない |
| `security-labs/` | `example.com/labs` | 演習の依存(go.mod / go.sum)の元 |

starter と reference は同じモジュール名なので、`go.work` で同時に開くことはできない。エディタでは `starter/` を開くか、gopls の設定で対象を選ぶ。

## よく使うコマンド

```bash
# 課題
go run ./scripts/exercise                  # 進捗一覧
go run ./scripts/exercise 05               # 課題05を詳しく(-race つき)
go run ./scripts/exercise 05 -norace       # C コンパイラが無い場合
go run ./scripts/exercise 05 -reference    # 完成形で(テストの確認)
go run ./scripts/lab status | start 01 | test 01   # セキュリティ演習

# starter で(cd starter)
go build ./... && go vet ./...
gofmt -l .                                 # フォーマットされていないファイル(gofmt -w . で直す)
go test -race ./...                        # 自分で書いたテスト
go doc example.com/rps/internal/domain     # パッケージの説明
GITHUB_CLIENT=fake DB_PATH=:memory: go run ./cmd/server   # 起動(課題13の後)

# 品質
golangci-lint run ./...                    # starter で(.golangci.yml はルートのもの)
go tool govulncheck -C starter ./...       # ルートで

# 教材の保守(テンプレートの管理者)
go run ./scripts/genstarter                # reference から starter を生成
go run ./scripts/genstarter -check
go run ./scripts/exercise -verify && go run ./scripts/exercise -check-order && go run ./scripts/lab verify
go run ./scripts/checksecrets
```

## サーバーの設定(環境変数)

`.env.example` を参照。`GITHUB_CLIENT=fake` なら GitHub に接続しない(メモリ上の Fake)。`DB_PATH=:memory:` ならファイルを作らない。

```bash
cp .env.example .env     # 必要に応じて編集(.env はコミットされない)
cd starter && set -a && . ../.env && set +a && go run ./cmd/server
```
