# CI/CD

方針の理由は [ADR-0014](adr/0014-ci-quality-gates.md)。

## ワークフロー

| ファイル | トリガー | 内容 |
|---|---|---|
| `.github/workflows/ci.yml` | PR・main への push | 品質検査・Lint・govulncheck・クロスコンパイル |
| `.github/workflows/codeql.yml` | PR・main への push・毎週 | CodeQL(Go・`security-extended`) |
| `.github/workflows/dependency-review.yml` | PR | 追加・更新される依存の脆弱性(High 以上で失敗) |
| `.github/workflows/exercise-guard.yml` | PR | `exercise/*` ブランチ・`lab-workspace/` を main に入れない |
| `.github/dependabot.yml` | 毎週 | gomod(`/`・`/reference`・`/starter`・`/security-labs`)と github-actions の更新 |

## `ci.yml` の job

| job | ステップ |
|---|---|
| quality | `gofmt -l` → `go mod tidy -diff`・`go mod verify` → `go vet`(ルート・reference・starter)→ `go test -race -coverprofile`(reference)→ `genstarter -check`(テンプレートのリポジトリだけ)→ `exercise -verify` → `exercise -check-order` → `lab verify` → ワークフローの検査 → `checksecrets` |
| lint | golangci-lint v2(ルート・reference)。設定は `.golangci.yml` |
| vuln | `go tool govulncheck`(ルート・reference)。govulncheck の版は `go.mod` の `tool` で固定 |
| build | `CGO_ENABLED=0` で linux/amd64・linux/arm64・darwin/arm64・windows/amd64 にクロスコンパイル(`-trimpath`・`-ldflags -X main.version`) |

## 品質ゲート

PR は、上のすべての job と CodeQL・Dependency Review・Exercise Guard が成功しないとマージできないようにする(GitHub の Ruleset。[GitHub 側の設定](github-settings.md))。

## 学習者のワークフロー(PR を作って CI を見る)

```bash
git switch -c feature/ex03
# 実装・go run ./scripts/exercise 03
git commit -am "課題03: HashSpec を実装" && git push -u origin HEAD
gh pr create --fill
gh pr checks --watch
```

払い出した自分のリポジトリでは、`genstarter -check` は動かない(starter を書き換えるのが学習なので)。
`exercise -verify` などの教材の検査は、完成形(reference)に対して行うので、学習の進み具合に関係なく通る。
課題15で、自分の starter を検査するワークフロー(`starter/ci/ci.yml`)を自分で書く。

## Action の SHA 固定と更新

Action はタグではなく**40桁のコミット SHA**で固定し、`# v7.0.1` とコメントで版を書く。Dependabot(github-actions)が SHA とコメントを更新する PR を作る。
手で調べるとき:

```bash
gh api repos/actions/setup-go/releases/latest -q .tag_name
gh api repos/actions/setup-go/commits/v7.1.0 -q .sha
```

## リリース(発展課題)

タグの push で各 OS 向けのバイナリを GitHub Release に添付する、来歴の証明(`actions/attest-build-provenance`)を付ける、などは [課題15](exercises/15-ci-cd-and-release.md) の発展課題。
