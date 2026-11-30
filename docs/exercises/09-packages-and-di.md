# 課題09: パッケージ設計と DI

**週9** / 実装場所: `starter/internal/service/service.go`(ex09 の部分)、`starter/internal/app/app.go`

## 1. 課題の目的

ユースケース(サービス層)を、**差し替えられる設計**で作る。依存は**コンストラクタで受け取り**、具体的な実装を選ぶのは `internal/app`(Composition Root)の1か所だけにする。
Go でよく使われる **Functional Options** パターンも書く。

## 2. 学習する概念

パッケージの責務と依存の向き / 循環 import の禁止(コンパイルエラー)/ `cmd/`・`internal/` の構成 / インターフェースを使う側で定義する /
コンストラクタ注入 / Functional Options / Composition Root / DI コンテナを使わない判断 / `defer`・`recover` / `context.WithoutCancel` / 構造体の埋め込みでテスト用の Store を作る

## 3. 背景知識

**パッケージの依存の向き**([アーキテクチャ](../architecture.md)):

```
cmd/server ──▶ internal/app(組み立て)──▶ httpapi ──▶ service ──▶ domain
                                     │                  │
                                     ├──▶ store ────────┤(service は store.Store インターフェースに依存)
                                     ├──▶ provision ────┘(service は自分で定義した Provisioner に依存)
                                     └──▶ github(REST / Fake)
```

Go は**循環 import をコンパイルエラーにする**。依存の向きが崩れると、すぐに気づける。

**名前**: パッケージ名は、短く・小文字・単数形で、中身を表す名前にする(`util`・`common`・`helpers` は避ける。何でも入る箱になる)。
呼び出し側では `service.New`・`store.NewMemory` のように**パッケージ名と一緒に読まれる**ので、`service.NewService` のような重複は避ける。

**コンストラクタ注入**: 依存を引数で受け取る。グローバル変数や `init()` で作らない。テストでは Fake や Stub を渡せる。

**Functional Options**: 省略できる設定が多いとき、可変長引数で「設定を変える関数」を受け取る。go-github(`gh.NewClient(gh.WithAuthToken(...))`)もこの形。

```go
type Option func(*Service)
func WithLease(d time.Duration) Option { return func(s *Service) { s.lease = d } }
svc := service.New(store, prov, service.WithLease(time.Minute))
```

| 方法 | 例 | 良い点 / 悪い点 |
|---|---|---|
| 引数を並べる | `New(st, p, clock, ids, logger, lease, n)` | 単純 / 増えると読めない・既定値を表せない |
| 設定の構造体 | `New(Config{Store: st, Lease: d})` | 一覧できる / ゼロ値と「指定なし」の区別が難しい |
| Functional Options | `New(st, p, WithLease(d))` | 既定値を持てる・後から足しやすい / 書く量が多い |

**DI コンテナを使わない**: Go では、wire・fx のような DI コンテナより、`main`(ここでは `internal/app`)に**手で書く**ことが多い。何が何に依存しているかが、コードを読めば分かる([ADR-0015](../adr/0015-di-without-container.md))。

**`context.WithoutCancel`**: HTTP のクライアントが切断すると、リクエストの ctx がキャンセルされる。そのまま GitHub の呼び出しや結果の保存に使うと、
「GitHub では作れたのに、保存がキャンセルされた」状態になる。処理と保存は、キャンセルを引き継がない ctx で最後まで行う。

**panic を要求の状態に残さない**: プロビジョナーにバグがあって panic しても、要求が PROCESSING のまま残らないよう、`defer` + `recover` でエラーに変える。

## 4. 実装する機能

### `service.go`(ex09 の部分)

- `WithClock`・`WithIDs`・`WithLogger`(nil なら既定のまま)・`WithLease`・`WithRecoverConcurrency`
- `New(st, p, opts...)` — 既定値: `clock.System{}`・`ids.UUID{}`・`logging.Discard()`・リース5分・並行数3
- `Get`(無ければ NOT_FOUND)・`List`
- `Process(ctx, r)` — 仕様はコメント。PENDING→PROCESSING を compare-and-set、プロビジョナーを呼び、SUCCEEDED / FAILED にする。
  **結果の保存は、別のメソッド(例: `finalize`)に分けておく**と、課題13で使い回せる

### `app.go`

`Build(ctx, cfg, logger, overrides)` — 設定から依存を組み立てる。仕様はコメント。

## 5. 実装対象ファイル

`starter/internal/service/service.go`・`starter/internal/app/app.go`

## 6. 受け入れ条件

`exercises/ex09/` のテスト名。例: 「プロビジョナーが panic しても、PROCESSING のまま残さず INTERNAL_ERROR で FAILED にする」「HTTP のクライアントが切断しても(ctx がキャンセルされても)、処理と保存を最後まで行う」

テストの `failingTransitionStore` は、`store.Store` を**埋め込んで**1つのメソッドだけを上書きしている。障害を注入するテストの書き方として読んでおくこと。

## 7. テスト方法

```bash
go run ./scripts/exercise 09
```

(starter をサーバーとして起動できるのは、起動時の復旧(`RecoverStale`)と作成(`Submit`)を実装する課題13の後)

## 8. 段階的なヒント

<details><summary>ヒント1</summary>

`New` は、既定値を入れた `&Service{...}` を作り、`for _, opt := range opts { opt(s) }` で上書きする。
</details>

<details><summary>ヒント2</summary>

panic をエラーに変える部品:

```go
func (s *Service) safely(fn func() (provision.Result, error)) (res provision.Result, err error) {
	defer func() {
		if v := recover(); v != nil {
			err = apperr.Wrap(apperr.CodeInternal, fmt.Errorf("panic: %v", v))
		}
	}()
	return fn()
}
```

名前付きの戻り値(`err`)なので、`defer` の中で書き換えられる。
</details>

<details><summary>ヒント3</summary>

`finalize`: 成功なら `store.Transition{To: SUCCEEDED, Repository: ..., Warnings: ...}`、失敗なら `apperr.CodeOf(perr)` でコードを決め、`apperr.Message(code)` を保存する。
遷移が `ok == false`(他が先に終端状態にした)なら、`Get` で最新を返す。保存がエラーならログを出して INTERNAL_ERROR。
</details>

## 9. 発展課題

- `google/wire` で `Build` を生成し、手書きと比べる
- `Service` を「受付(Submit)」と「処理(Process)」に分けるとしたら、どう分ける?
- `go list -deps ./internal/service` で、service が何に依存しているかを確かめる。`domain` から `store` に依存したら何が起きる?

## 10. 完了後に理解しておくべきこと

1. DI で何が変わった? DI なしでは、テストをどう書くことになる?
2. インターフェースを「使う側」に置く理由は?
3. Functional Options はどんなときに向いている?
4. `context.WithoutCancel` を使わないと、どんな不整合が起きる?
5. `new` で具体的な実装を作っている場所は、どこ?(`grep -rn "store.Open\|github.NewREST" starter/`)
