# テスト戦略

方針の理由は [ADR-0011](adr/0011-testing-strategy.md)。

## 種類と置き場所

| 種類 | 置き場所 | 実行 | 何を確かめる |
|---|---|---|---|
| 受け入れテスト(課題ごと) | `exercises/exNN/*_test.go` | `go run ./scripts/exercise NN`(`-reference` で完成形) | 課題の仕様。学習者の実装の合否 |
| 契約テスト | `reference/internal/store/storetest/contract.go` | 課題05・12の受け入れテスト、`reference/internal/store/*_test.go` | Memory と SQLite が同じ振る舞いをする |
| 完成形の単体テスト | `reference/internal/**/_test.go` | `cd reference && go test -race ./...` | 完成形だけの補足(Fuzz など) |
| ミューテーション検査 | `exercises/mutants/retry.json` | `go run ./scripts/exercise 10` | 学習者のテストの強さ |
| 課題の順番の検査 | `scripts/exercise`(`-check-order`) | CI | 課題 N が課題 N までの実装だけで通り、N-1 までの実装では失敗する |
| 演習の健全性 | `security-labs/*/security_test.go.txt` | `go run ./scripts/lab verify` | 脆弱版でテストが失敗し、修正版で通る |
| 実 API テスト | 手動 | [課題16](exercises/16-final-project.md#24-実-api-テスト任意注意して行う) | 本物の GitHub での動作(専用の Organization で) |

## 書き方の約束

- **標準ライブラリだけ**で書く(testify などは使わない)。比較は `slices.Equal`・`maps.Equal`・`errors.Is`・`errors.As`
- **テーブル駆動テスト**と `t.Run` のサブテスト。`t.Run` の名前は日本語で、受け入れ条件として読めるように書く
- 外部の依存は**手書きの Fake**(`github.Fake`・`store.Memory`・`clock.Fake`・`ids.Sequence`)。呼ばれ方より**結果(状態)**を検証する
- 障害の注入は、インターフェースを**埋め込んだ構造体**で1つのメソッドだけを上書きする(`failingTransitionStore`)か、`github.Fake.Script` で行う
- 時間に関係するテストは `testing/synctest`。実際に待たず、時間を正確に検証できる。止まったままの goroutine が残ると失敗するので、**リークの検出**にもなる
- 並行処理のテストは goroutine で同時に呼び、`-race` で検査する
- 通常のテストは**ネットワークに出ない**(GitHub は Fake、HTTP は `httptest`、SSRF の演習は `RoundTripper` の偽物)

## データ競合の検出(`-race`)

`-race` は cgo が必要(C コンパイラ)。`go run ./scripts/exercise` は、`go env CGO_ENABLED` が 1 なら自動で `-race` を付ける。CI(ubuntu)では常に付く。
C コンパイラが無い環境(Windows で gcc が無いなど)では `-norace` で実行できるが、データ競合は検出されない。

## カバレッジ

```bash
cd reference && go test -coverprofile=c.out ./... && go tool cover -func=c.out | tail -1
go tool cover -html=c.out
```

カバレッジは「通った行」しか分からない。**異常系と境界値**のテストがあるかを、課題のテスト名とミューテーション検査で確かめる。CI はカバレッジを artifact として保存するが、ゲートにはしていない。

## 受け入れテストの仕組み

`go test -overlay` で、`exercises/exNN/x_test.go` を `starter/<target>/zz_exNN_x_test.go` に**あるものとして**コンパイルする(ファイルはコピーしない)。
starter と reference は**同じモジュール名**(`example.com/rps`)なので、同じテストがどちらにも当てられる([ADR-0003](adr/0003-starter-generation.md))。
対象のパッケージにもともとある `_test.go`(完成形のテストや、学習者が書いたテスト)は、名前がぶつからないよう overlay で隠す。
