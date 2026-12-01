# 15週間 学習ロードマップ

**想定**: 平日1日 約1時間 × 5日 = 週5時間。忙しい週は「**最低ライン**」(✅)だけで次へ進めるように、課題を小さく分けてある。
遅れても大丈夫。**週ではなく「受け入れ条件を満たしたか」**で進む。

## 進め方(毎週の流れ)

```
月: 目標を確認 → 課題文(docs/exercises/NN-*.md)の「背景知識」「実装する機能」を読む
火〜木: ヒントを見ずに実装 → go run ./scripts/exercise NN で確認 →(詰まったら)ヒント1 → 2 → 3 の順に
金: 受け入れ条件を満たす → 「理解しておくべきこと」に答える(声に出す/書く)→ コミット・PR・CI の結果を見る
```

1. **まず自分で設計・実装する**(15〜20分考えてから、ヒントを見る)
2. 詰まったら `ヒント1 → 2 → 3` の順に。**`reference/` を見るのは最後の手段**
3. AI を使うなら: 「**自分の案**を貼ってレビューしてもらう」「エラーの原因を一緒に調べる」「設計の選択肢を比べてもらう」。「全部書いて」は頼まない
4. 毎週、PR を作って CI の結果を見る([CI/CD](ci-cd.md))

## 全体像

| Phase | 週 | 課題 | 主題 |
|---|---|---|---|
| **1. Go の言語の基礎** | 1 | [01 基本と型](exercises/01-basics-and-types.md) | モジュール・定義型・構造体・メソッド・ゼロ値・Union の無い設計 |
| | 2 | [02 スライス・マップ・ジェネリクス](exercises/02-slices-maps-generics.md) | スライスの共有・マップ・rune・ジェネリクス・イテレータ |
| | 3 | [03 インターフェース](exercises/03-interfaces.md) | 暗黙の実装・io.Writer・値/ポインタレシーバ |
| | 4 | [04 エラー処理](exercises/04-errors.md) | ラップ・errors.Is/As/AsType・errors.Join・nil の罠 |
| **2. 並行処理** | 5 | [05 goroutine と channel](exercises/05-goroutines-and-channels.md) | goroutine・channel・select・sync・データ競合・リーク |
| | 6 | [06 context とタイムアウト・リトライ](exercises/06-context-timeout-retry.md) | context・タイマー・指数バックオフ・synctest |
| **3. アプリを組み立てる** | 7 | [07 入力値検証と設定](exercises/07-validation-and-config.md) | encoding/json/v2・構造体タグ・環境変数 |
| | 8 | [08 HTTP API](exercises/08-http-api.md) | net/http・ServeMux・ミドルウェア・タイムアウト・graceful shutdown |
| | 9 | [09 パッケージ設計と DI](exercises/09-packages-and-di.md) | 依存の向き・Functional Options・Composition Root |
| | 10 | [10 テストとベンチマーク](exercises/10-testing.md) | テーブル駆動・Fuzzing・ベンチマーク・ミューテーション |
| | 11 | [11 外部API連携とエラー分類・ログ](exercises/11-external-api-and-logging.md) | go-github・エラー分類・slog・秘密の秘匿 |
| **4. 実践・セキュリティ・CI/CD** | 12 | [12 データベース](exercises/12-database.md) | database/sql・SQLite・制約・トランザクション・embed |
| | 13 | [13 冪等性と障害からの復旧](exercises/13-idempotency-and-recovery.md) | Idempotency-Key・compare-and-set・reconcile |
| | 14 | [14 セキュリティ](exercises/14-security.md) | 8つの脆弱性・CodeQL・gosec・govulncheck |
| | 15 | [15 CI/CD とリリース](exercises/15-ci-cd-and-release.md) + [16 最終課題](exercises/16-final-project.md) | GitHub Actions・品質ゲート・クロスコンパイル・pprof・レビュー |

> **TS版との違い**: TS版は12週。Go 版は、言語の基礎(01〜04)と並行処理(05・06)に時間を使うため15週にした。
> 特に、TS版では課題08に含まれていた「エラーの扱い」を、Go では言語の基礎として課題04に独立させている。

### 課題どうしの依存(順番に進める理由)

```
01 型 ─▶ 02 スライス ─▶ 03 IF ─▶ 04 エラー ─▶ 05 並行 ─▶ 06 context ─▶ 07 検証 ─▶ 08 HTTP ─▶ 09 DI ─▶ 10 テスト(06の retry が題材)
                                                                                         │
                                       11 外部API(06・04を使う)◀─────────────────────┘
                                                │
                                       12 DB(05の契約テスト)─▶ 13 冪等性(05・09・11を使う)─▶ 14 セキュリティ ─▶ 15 CI/CD ─▶ 16 最終
```

starter は「前の課題を実装済み」であることを前提にしている。**飛ばすと、後の課題のテストが「未実装です」で止まる**ので、順番に。
CI の `go run ./scripts/exercise -check-order` で、「課題 N は課題 N までの実装だけで通る」ことを確かめている。

---

## Week 1 — Go の基本と型 [課題01]

- **学習目標**: Go のプロジェクトの形(モジュール・パッケージ・`go` コマンド)に慣れる。定義型と構造体で、ドメインを表す
- **学ぶ技術**: `go.mod`・`go run`・`go test`・`go vet`・`gofmt`・`go doc`、公開/非公開、定義型、定数、構造体、メソッド、ポインタ、ゼロ値、`switch`、`for range`
- **作業順序**
  1. [開発環境](development-environment.md)を整え、`go version`・`go run ./scripts/exercise` を動かす
  2. 課題文の「背景知識」を読む。`go doc example.com/rps/internal/domain`(starter で)で、型の一覧を見る
  3. `Valid`・`ParseRequestStatus` ✅最低ライン
  4. `CanTransition`・`IsTerminal`・`CheckTransition`
  5. `Validate`。理解度の確認
- **完了条件**: `go run ./scripts/exercise 01` が合格
- **発展課題**: 状態ごとの型とインターフェースで設計し直して比べる

## Week 2 — スライス・マップ・ジェネリクス [課題02]

- **学習目標**: スライスが配列を共有する仕組みを理解し、意図しない共有を防げる。ジェネリクスとイテレータで、型に依存しない部品を書く
- **作業順序**
  1. `len`・`cap`・`append` の挙動を、小さなプログラムで観察する(課題文の例を `go run` で試す)
  2. `ValidOwner`・`ValidRepositoryName`・`ValidTopic` ✅最低ライン
  3. `ValidDescription`(rune で数える)
  4. `SortedTopics`・`HasDuplicate`・`Clone`
  5. `page.Map`・`Slice`・`Filter`
- **完了条件**: `go run ./scripts/exercise 02` が合格

## Week 3 — インターフェース [課題03]

- **学習目標**: 暗黙の実装・小さなインターフェース・値/ポインタレシーバの違いを、標準ライブラリの例で説明できる
- **作業順序**
  1. `io.Writer` を受け取る関数を1つ書いて、`os.Stdout`・`bytes.Buffer`・`sha256.New()` に書き込んでみる
  2. `RepositorySpec.String`・`HashSpec` ✅最低ライン
  3. `clock.Fake`(Mutex)
  4. `ids.Sequence`(atomic)。値レシーバにすると何が起きるか試す
- **完了条件**: `go run ./scripts/exercise 03` が合格(`-race` つき)

## Week 4 — エラー処理 [課題04]

- **学習目標**: エラーのラップ・判定・取り出しを、`==` や型アサーションでなく `errors` パッケージで書ける。nil インターフェースの罠を説明できる
- **作業順序**
  1. 「nil の罠」を小さなプログラムで再現する
  2. `New`・`Wrap`・`Error`・`Unwrap` ✅最低ライン
  3. `Is`・`Status`・`Message`・`Known`・`CodeOf`
  4. `Issues`(連鎖をたどる)・`Validation`
- **完了条件**: `go run ./scripts/exercise 04` が合格

## Week 5 — goroutine と channel [課題05]

- **学習目標**: goroutine の終わらせ方を設計できる。データ競合を `-race` で見つけ、ロックか channel で防げる
- **作業順序**
  1. わざとデータ競合のあるプログラムを書き、`go run -race` で報告を読む
  2. `store.Memory`(契約テストを読みながら)✅最低ライン
  3. `conc.MapLimit` の順番の保持と並行数の制限
  4. エラーとキャンセル。goroutine を残さない
- **完了条件**: `go run ./scripts/exercise 05` が合格

## Week 6 — context とタイムアウト・リトライ [課題06]

- **学習目標**: context で「いつまで続けてよいか」を伝え、タイムアウトとリトライを自分で書ける
- **作業順序**
  1. `context.WithTimeout` と `select` の小さな例を書く
  2. `Backoff` ✅最低ライン
  3. `Do`(成功・再試行しない・使い切る・ヒント)
  4. `Do` のキャンセル
  5. `WithTimeout`(goroutine をリークさせない)
- **完了条件**: `go run ./scripts/exercise 06` が合格

## Week 7 — 入力値検証と設定 [課題07]

- **学習目標**: 外から来る値を検証してから使う。JSON の v1 と v2 の違いを説明できる
- **作業順序**
  1. 課題文の表(v1 と v2 の違い)を、自分で試して確かめる
  2. `ValidateIdempotencyKey`・`ValidCorrelationID`・`ParseListQuery` ✅最低ライン
  3. `DecodeCreateRequest`
  4. `config.Load`
- **完了条件**: `go run ./scripts/exercise 07` が合格

## Week 8 — HTTP API [課題08]

- **学習目標**: net/http だけで API を作り、ミドルウェア・タイムアウト・graceful shutdown を実装できる
- **作業順序**
  1. API を**先に紙に設計**(エンドポイント・ステータス・エラー形式)してから [API 仕様](api-specification.md) と比べる
  2. `writeError`・`NewHandler` の healthz と 404 ✅最低ライン
  3. ミドルウェア
  4. POST・GET
  5. `NewServer`・`Serve`
- **完了条件**: `go run ./scripts/exercise 08` が合格

## Week 9 — パッケージ設計と DI [課題09]

- **学習目標**: 依存の向きを図で説明でき、Functional Options とコンストラクタ注入で差し替えられる設計にできる
- **作業順序**
  1. [アーキテクチャ](architecture.md)を読み、`go list -deps` で依存を確かめる
  2. Functional Options と `New`・`Get`・`List` ✅最低ライン
  3. `Process`(panic の回復・`WithoutCancel`)
  4. `app.Build`
- **完了条件**: `go run ./scripts/exercise 09` が合格

## Week 10 — テストとベンチマーク [課題10]

- **学習目標**: バグを見つけられるテストを設計できる。カバレッジの限界を説明できる
- **作業順序**
  1. 観点を洗い出す(正常・異常・境界・副作用・キャンセル)
  2. 回数・エラーの種類のテスト ✅最低ライン
  3. 待ち時間のテスト(synctest)
  4. `go run ./scripts/exercise 10` で見逃したミュータントのヒントを読み、テストを足す
  5. Fuzz テストとベンチマーク
- **完了条件**: 12/12 のミュータントを検出し、Fuzz テストが通る

## Week 11 — 外部API連携とエラー分類・ログ [課題11]

- **学習目標**: GitHub の失敗を分類し、再試行してよいものだけを再試行する。結果が分からない失敗でも、二重に作らない。ログに秘密を出さない
- **作業順序**
  1. 分類表を読み、`Classify` ✅最低ライン
  2. `Retryable`・`DelayHint`・`ToCode`
  3. `RedactString`・`ReplaceAttr`
  4. `Provision`(共通の呼び出し口を作る)
  5. 結果が分からない失敗の扱いと `Reconcile`
- **完了条件**: `go run ./scripts/exercise 11` が合格

## Week 12 — データベース [課題12]

- **学習目標**: database/sql の作法(プレースホルダ・Close・Err・トランザクション)と、制約でデータを守る設計ができる
- **作業順序**
  1. [DB 設計](database-design.md)を**読まずに**テーブルを設計し、比べる
  2. マイグレーションの SQL と `Migrate` ✅最低ライン
  3. `CreateOrGet`・`FindByID`
  4. `Transition`・`List`・`FindStale`
  5. 制約のテストと SQL インジェクション耐性
- **完了条件**: `go run ./scripts/exercise 12` が合格(契約テストは課題05と同じもの)

## Week 13 — 冪等性と障害からの復旧 [課題13]

- **学習目標**: どの時点で落ちても、二重作成や不整合が起きない設計と実装ができる
- **作業順序**
  1. 失敗点を時系列で書き出し、それぞれの対処を設計する([ADR-0007](adr/0007-idempotency.md) を**見ずに**)
  2. `Submit` の新規・再送・内容違い ✅最低ライン
  3. 処理中(リース内・リース切れ)
  4. `Recover`・`RecoverStale`
  5. starter を起動し、curl で再送しても二重に作られないことを確かめる
- **完了条件**: `go run ./scripts/exercise 13` が合格。starter が動く

## Week 14 — セキュリティ [課題14]

- **学習目標**: 代表的な脆弱性を攻撃して理解し、修正する。ツールが何を検出し、何を検出しないかを知る
- **作業順序**: 演習 01・04・07 ✅最低ライン → 残りの演習 → 自分の PR で CodeQL の結果を見る → govulncheck・gosec を自分の starter に
- **完了条件**: 取り組んだ演習のテストが通る。各演習で CodeQL が検出した/しなかった理由を説明できる

## Week 15 — CI/CD とリリース・最終課題 [課題15・16]

- **学習目標**: 品質ゲートを自分で組み、Go のアプリを配る形にする。作ったものをレビューし、設計の意図を説明できる
- **作業順序**
  1. `starter/ci/ci.yml` を直す ✅最低ライン
  2. 自分のリポジトリで PR を作り、ゲートが効くことを確かめる
  3. クロスコンパイルと pprof(課題15の発展課題)
  4. 最終課題のチェックリストとふりかえり
- **完了条件**: `go run ./scripts/exercise` がすべて合格。CI がグリーン。設計の説明ができる

---

## 最終確認(全課題の後)

次の問いに、**何も見ずに**答えられれば、このプロジェクトの目的は達成。

1. このシステムのパッケージの構成と、依存の向きは? なぜそうした?
2. 同じリクエストを2回送ったら、何が起きる? プロセスが途中で落ちたら?
3. goroutine を起動するとき、何を決めておく必要がある?
4. GitHub がタイムアウトしたとき、なぜ単純に再試行してはいけない場合がある?
5. エラーをどこでラップし、どこで判定している? 利用者に返すエラーと、ログのエラーはどう違う?
6. このテストが「バグを見つけられる」と、どうやって確かめる?
7. 秘密情報を守るために、どこで何をしている(型・ログ・CI・リポジトリの設定)?
8. CodeQL・gosec・govulncheck は、それぞれ何を見つけて、何を見つけない?
9. 本番に出す前に足りないものは?(認証・監視・バックアップ・複数インスタンス…)
