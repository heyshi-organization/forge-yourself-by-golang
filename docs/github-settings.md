# GitHub 側の設定

ワークフローのファイルだけでは有効にならない設定。**画面か API で自分で設定し、実際に有効になっていることを確かめる**こと(設定したつもりで無効、を完了扱いにしない)。

## 1. Code security(Settings → Code security)

| 機能 | public リポジトリ | 設定 |
|---|---|---|
| Dependency graph | 無料 | 有効(Dependency Review と Dependabot の前提) |
| Dependabot alerts / security updates | 無料 | 有効 |
| Code scanning(CodeQL) | 無料 | `.github/workflows/codeql.yml` を使う(Default setup ではなく Advanced setup) |
| Secret Protection(Secret Scanning・Push Protection) | 無料 | 有効 |

確認:

```bash
gh api repos/<owner>/<repo> -q '.security_and_analysis'
```

## 2. ブランチの保護(Settings → Rules → Rulesets)

`main` に Ruleset を作る。

- Restrict deletions・Block force pushes
- Require a pull request before merging
- Require status checks to pass: CI の各 job(`品質検査…`・`Lint(golangci-lint) (.)`・`Lint(golangci-lint) (reference)`・`依存の脆弱性検査(govulncheck)`・`リリース用のビルド…`)、`CodeQL(Go)`、`依存の差分の検査`、`演習コードを main に入れない`
- Require code scanning results(CodeQL。High 以上でブロック)

(チェックの名前は、一度 PR で CI を動かすと候補に出てくる)

## 3. Actions(Settings → Actions → General)

- Workflow permissions: **Read repository contents**(既定のトークンを読み取りだけにする)
- Fork pull request workflows: **Require approval for first-time contributors**(またはすべての外部の貢献者)
- Allow GitHub Actions to create and approve pull requests: 無効

## 4. 実 API テスト用のトークン(課題16・任意)

Fine-grained personal access token を、**テスト用の Organization 専用**に作る。Repository permissions は Administration(Read and write)と Metadata(Read-only)だけ。有効期限は短く。
トークンは `.env`(コミットされない)にだけ書き、終わったら削除する。
