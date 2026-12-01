# 課題一覧

15個の課題 + 最終課題。**番号順**に進める(後ろの課題は、前の課題の実装を使う)。週との対応は [学習ロードマップ](../learning-roadmap.md)。

| # | 課題 | 週 | 実装する場所(`starter/internal/` 配下) | 確認 |
|---|---|---|---|---|
| [01](01-basics-and-types.md) | Go の基本と型(ドメインモデル・状態遷移) | 1 | `domain/request.go` `domain/statemachine.go` | `go run ./scripts/exercise 01` |
| [02](02-slices-maps-generics.md) | スライス・マップ・ジェネリクス | 2 | `domain/names.go` `domain/clone.go` `page/page.go` | `… 02` |
| [03](03-interfaces.md) | インターフェース | 3 | `domain/hash.go` `clock/clock.go` `ids/ids.go` | `… 03` |
| [04](04-errors.md) | エラー処理 | 4 | `apperr/apperr.go` | `… 04` |
| [05](05-goroutines-and-channels.md) | goroutine と channel | 5 | `conc/conc.go` `store/memory.go` | `… 05` |
| [06](06-context-timeout-retry.md) | context とタイムアウト・リトライ | 6 | `retry/retry.go` `retry/timeout.go` | `… 06` |
| [07](07-validation-and-config.md) | 入力値検証と設定 | 7 | `input/input.go` `config/config.go` | `… 07` |
| [08](08-http-api.md) | HTTP API(net/http) | 8 | `httpapi/server.go` `httpapi/middleware.go` | `… 08` |
| [09](09-packages-and-di.md) | パッケージ設計と DI | 9 | `service/service.go`(ex09) `app/app.go` | `… 09` |
| [10](10-testing.md) | テストとベンチマーク(**テストを書く**) | 10 | `retry/retry_learner_test.go` `domain/names_fuzz_test.go` | `… 10`(ミューテーション検査) |
| [11](11-external-api-and-logging.md) | 外部API連携とエラー分類・ログ | 11 | `github/classify.go` `logging/logging.go` `provision/provision.go` | `… 11` |
| [12](12-database.md) | データベース(database/sql + SQLite) | 12 | `store/sqlite.go` `store/migrations/*.sql` | `… 12` |
| [13](13-idempotency-and-recovery.md) | 冪等性と障害からの復旧 | 13 | `service/service.go`(ex13) | `… 13` |
| [14](14-security.md) | セキュリティ演習 | 14 | `lab-workspace/`(`exercise/*` ブランチ) | `go run ./scripts/lab status` |
| [15](15-ci-cd-and-release.md) | CI/CD とリリース | 15 | `starter/ci/ci.yml` | `… 15` |
| [16](16-final-project.md) | 最終課題(レビュー・品質改善・実 API テスト) | 15〜 | — | チェックリスト |

## 共通のルール

1. **課題文 → 自分で設計 → 実装 → 受け入れテスト**の順。ヒントは `ヒント1 → 2 → 3`(だんだん具体的)。詰まったら `reference/`(最後の手段。見たら閉じて自分で書き直す)
2. `panic(notimpl.Ex("NN"))` と `TODO(exNN)` の箇所が、その課題で実装する場所。それ以外は**最初から用意された部分(given)**で、変更しない
3. 型と関数のシグネチャは用意されている。Go はパッケージ単位でコンパイルするので、シグネチャが無いと他の課題のコードもコンパイルできないため([ADR-0003](../adr/0003-starter-generation.md))
4. テストファイルは**読んでよい**(仕様書として)。ただし、テストを通すためだけの実装(テストの入力を決め打ちする等)はしない
5. コミットは小さく。PR を作って CI を見る
6. AI に相談するときは、**自分の案を先に書く**

## 受け入れテストの仕組み

```
exercises/ex03/hash_test.go      ← 1行目の「//forge:target internal/domain」で、どのパッケージのテストとして動かすかを決める
exercises/mutants/retry.json     ← 課題10のミュータント
```

- `go run ./scripts/exercise 03` は、`exercises/ex03/` のテストを、`go test -overlay` で `starter/internal/...` の中に**あるものとして**実行する(ファイルはコピーしない)
- テスト名は `TestEx03_...`。`t.Run` の日本語が受け入れ条件
- 可能なら `-race`(データ競合の検出)付きで実行する。cgo(C コンパイラ)が無い環境では `-norace`
- `go run ./scripts/exercise 03 -reference`: 完成形で同じテストを実行する(テストが正しいことの確認。通常は不要)
- 教材の検査(CI): `go run ./scripts/exercise -verify`(完成形で全部通る)・`-check-order`(課題 N は課題 N までの実装だけで通り、課題 N-1 までの実装では失敗する)
