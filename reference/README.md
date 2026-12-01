# reference(完成形)

⚠️ **学習中は見ない**。答え合わせと、詰まったときの最後の手段。見たら、閉じて自分で書き直すこと。

```bash
cd reference
go test -race ./...
GITHUB_CLIENT=fake DB_PATH=:memory: go run ./cmd/server
```

教材の管理者へ: `starter/` はここから `go run ./scripts/genstarter` で生成する。`// @starter-begin exNN` … `// @starter-else` … `// @starter-end` の印で、課題で書かせる部分を囲む(SQL は `--`)。
変更したら `go run ./scripts/exercise -verify`・`-check-order`・`go run ./scripts/genstarter -check` を実行する。
