# テンプレートから払い出して学習を始める

このリポジトリは GitHub のテンプレート(として使う想定)。教材を汚さないよう、**自分のリポジトリを払い出して**、そこで学習する。

## 1. 払い出す

```bash
gh repo create <owner>/<repo> --public --template heyshi-organization/forge-yourself-by-golang
git clone https://github.com/<owner>/<repo>.git && cd <repo>
```

public がおすすめ(CodeQL・Secret Scanning などのセキュリティ機能が無料で使える)。private にする場合は、使える機能がプランによって変わる。

## 2. 設定する

[GitHub 側の設定](github-settings.md)の 1〜3 を行う。

## 3. 確かめる

```bash
go run ./scripts/exercise -verify   # 完成形で全部通る
go run ./scripts/exercise           # 自分の進捗(最初は全部「未着手」)
```

## 払い出したリポジトリでの注意

- `starter/` を書き換えるのが学習なので、CI の `genstarter -check` はテンプレートのリポジトリでだけ動く(`github.repository` で判定)
- 教材が更新されたときは、テンプレートの変更を自分で取り込む(`git remote add upstream ...` して `reference/`・`exercises/`・`docs/` などを選んで取り込む)。`starter/` は自分のコードなので上書きしない
- `reference/` は消してもよい(見ないため)。ただし `go run ./scripts/exercise 10`(ミューテーション検査)と `-verify` は reference を使う

## テンプレートとして設定する(教材の管理者向け)

Settings → General → **Template repository** にチェック。
