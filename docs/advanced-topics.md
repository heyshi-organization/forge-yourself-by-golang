# 発展課題

全課題の後に、興味に合わせて選ぶ。各課題の「発展課題」も参照。

## Go の言語・ツール

- **`go generate` と `stringer`**: `github.Kind` の `String()` を手書きせず、`//go:generate stringer -type=Kind` で生成する。生成物はコミットする?しない?
- **build タグ**: `//go:build integration` で、実 API のテストを通常のテストから分ける
- **`sync.Pool`・エスケープ解析**: `go build -gcflags=-m` で、どの値がヒープに逃げるかを見る。ベンチマークの `-benchmem` と合わせて、アロケーションを減らす
- **`unsafe`・cgo**: 何ができて、何を失うか(移植性・GC の保証・クロスコンパイル)を調べる。このプロジェクトで使わない理由を説明する
- **ジェネリックなメソッド(Go 1.27)**: `Page[T]` にジェネリックなメソッドを足す
- **`go fix` の modernizer**: `go fix ./...` で、古い書き方を新しい書き方に直す。何が変わる?

## API・アプリ

- **OpenAPI**: API 仕様を OpenAPI 3.1 で書き、テストで応答が仕様に合うかを確かめる(あるいはコードから生成する)
- **認証**: API トークンか OIDC で認証し、`ownerType=user` の owner を認証ユーザーに限定する。認可(誰がどの要求を見られるか)も設計する
- **非同期処理**: 受付と処理を分ける(202 Accepted + ワーカー)。SQLite をキューにする方法と、その限界
- **複数インスタンス**: 同じ DB を複数のプロセスで使うときの問題(リース切れ直後の復旧の競合・SQLite の制約)。PostgreSQL に移すとしたら何が変わる?
- **可観測性**: OpenTelemetry でトレースとメトリクスを出す。`runtime/trace` の FlightRecorder(Go 1.25)
- **`net/http/pprof`**: ループバックの別ポートで公開し、負荷をかけてプロファイルを取る

## 配布・運用

- **コンテナ**: `FROM scratch` か distroless で、cgo なしの単一バイナリを動かす。`GOMAXPROCS` はコンテナの CPU 制限に従う(Go 1.25〜)
- **リリースの自動化**: タグで各 OS 向けのバイナリを作り、GitHub Release に添付する。来歴の証明(`actions/attest-build-provenance`)
- **SBOM**: `go version -m` でバイナリに埋め込まれた依存を見る。SBOM を生成して添付する

## Kubernetes への橋渡し

このサービスの「GitHub の実際の状態を確かめて、記録を合わせる(reconcile)」という考え方は、Kubernetes のコントローラー(controller-runtime・kubebuilder)の **Reconcile ループ**と同じ。

- 「望ましい状態(作成要求)」と「実際の状態(GitHub 上のリポジトリ)」を比べ、差を埋める処理を、**何度呼ばれても同じ結果になる**ように書く
- 失敗したら、後でもう一度呼ばれる(リトライはフレームワークが行う)
- 発展: このサービスを、`RepositoryRequest` というカスタムリソース(CRD)と、それを reconcile するコントローラーとして作り直す設計を書いてみる
  (kind のクラスタと kubebuilder で動かすのは、このプロジェクトの範囲外)
