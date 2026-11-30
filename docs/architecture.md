# アーキテクチャ

## 全体

```
                    ┌──────────────────────── example.com/rps ────────────────────────┐
HTTP クライアント ─▶ │ httpapi ─▶ service ─▶ provision ─▶ github(Client: REST / Fake)│ ─▶ GitHub API
                    │   │           │                                                   │
                    │   ▼           ▼                                                   │
                    │ input       store(Store: SQLite / Memory)                        │ ─▶ SQLite
                    │                                                                   │
                    │ 共通: domain・apperr・retry・conc・page・clock・ids・logging・secret │
                    │ 組み立て: app(Composition Root)  起動: cmd/server                  │
                    └───────────────────────────────────────────────────────────────────┘
```

## パッケージと責務

| パッケージ | 責務 | 依存してよいもの |
|---|---|---|
| `domain` | 作成要求のモデル・状態遷移・名前の検査・ハッシュ | 標準ライブラリだけ |
| `page`・`clock`・`ids`・`secret`・`notimpl` | 小さな共通部品 | 標準ライブラリだけ |
| `apperr` | 利用者に返すエラーのコードとカタログ | 標準ライブラリだけ |
| `retry`・`conc` | タイムアウト・リトライ・並行数の制限 | 標準ライブラリだけ |
| `input` | HTTP の入力(ボディ・ヘッダ・クエリ)の検証と変換 | `domain`・`apperr`・`store`(ListFilter) |
| `config` | 環境変数からの設定 | `secret` |
| `store` | 作成要求の保存(`Store` インターフェース・`Memory`・`SQLite`) | `domain`・`page` |
| `github` | GitHub API との境界(`Client`・`REST`・`Fake`)とエラーの分類 | `domain`・`apperr`・`retry`・`clock`・go-github |
| `logging` | slog の Logger と秘密の秘匿 | 標準ライブラリだけ |
| `provision` | タイムアウト・リトライ・「結果が分からない失敗」への対処を持つ作成処理 | `github`・`retry`・`apperr`・`domain`・`clock`・`logging` |
| `service` | ユースケース(受付・処理・復旧) | `store`・`domain`・`apperr`・`conc`・`provision`(型だけ)・`clock`・`ids`・`logging`・`page` |
| `httpapi` | HTTP の受け取り・返却・ミドルウェア・サーバー | `service`(型だけ)・`input`・`apperr`・`domain`・`page`・`store` |
| `app` | 依存の組み立て(具体的な実装を選ぶ唯一の場所)と起動 | すべて |
| `cmd/server` | main(シグナルを受けて `app.Run` を呼ぶ) | `app` |

依存は**上から下への一方向**。Go は循環 import をコンパイルエラーにするので、崩れるとすぐに分かる。

## 依存の注入(DI)

- `service` は、自分が使う操作を**自分で定義したインターフェース**(`service.Provisioner`)と、`store.Store` で受け取る
- `httpapi` は `httpapi.Service`(使う側のインターフェース)で受け取る。テストではスタブに差し替える
- 時計(`clock.Clock`)と ID(`ids.Generator`)も注入し、テストで時刻と ID を固定する
- 設定が多いものは **Functional Options**(`service.New(st, p, service.WithLease(d))`・`provision.NewResilient(c, provision.WithTimeout(d))`)
- 具体的な実装(`store.Open`・`github.NewREST`)を作るのは `app.Build` だけ。DI コンテナは使わない([ADR-0015](adr/0015-di-without-container.md))

## 処理のモデル

- **同期処理**: POST の応答を返す前に、GitHub での作成まで行う(キューやワーカーを使わない)。学習の焦点を「障害と冪等性」に絞るため([ADR-0002](adr/0002-architecture.md))
- **並行性**: `net/http` はリクエストごとに goroutine を作る。共有の状態は Store(ロック・トランザクション・compare-and-set)だけが持つ
- **キャンセル**: リクエストの ctx は DB と GitHub の呼び出しまで渡す。ただし作成処理と結果の保存は `context.WithoutCancel` で、クライアントの切断で中断しない
- **復旧**: 起動時に `RecoverStale` が、中断されたまま残っている要求を、並行数を制限して復旧する

## starter と reference

`starter/` は `reference/` から `scripts/genstarter` で生成する。印(`// @starter-begin exNN` … `// @starter-else` … `// @starter-end`)で囲んだ部分を、
`panic(notimpl.Ex("NN"))` などに置き換える([ADR-0003](adr/0003-starter-generation.md))。
受け入れテストは `exercises/` にあり、`go test -overlay` で starter(または reference)のパッケージの中にあるものとして実行する。
