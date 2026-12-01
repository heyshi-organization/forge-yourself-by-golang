# starter(あなたがコードを書く場所)

`reference/`(完成形)から `scripts/genstarter` で生成した、未完成のアプリ。

- `panic(notimpl.Ex("NN"))` と `TODO(exNN)` の箇所が、課題 NN で実装する場所
- それ以外(型・シグネチャ・用意済みの関数)は変更しない
- 課題の順番と内容: [docs/exercises/README.md](../docs/exercises/README.md)

```bash
cd starter
go build ./... && go vet ./...      # いつでもコンパイルは通る(未実装の箇所は実行すると panic する)
cd .. && go run ./scripts/exercise  # 進捗
```

`ci/ci.yml` は課題15の雛形(わざと危険・不十分にしてある)。
`internal/retry/retry_learner_test.go` と `internal/domain/names_fuzz_test.go` は課題10で自分で書くテスト。
