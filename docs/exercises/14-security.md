# 課題14: セキュリティ

**週14**(2週に分けてもよい)/ 実装場所: `lab-workspace/`(`exercise/*` ブランチだけ)

## 1. 課題の目的

代表的な脆弱性を**自分で攻撃して**理解し、修正する。CodeQL などのツールが**何を検出し、何を検出できないか**を、自分の PR で確かめる。
Go の言語や標準ライブラリで**防げるもの・防げないもの**を区別できるようになる。

## 2. 学習する概念

SQL インジェクション / コマンドインジェクション / パストラバーサル(`os.Root`)/ 入力検証の不備(Mass Assignment)/ 秘密のハードコード / エラー情報の漏洩 / 認可の欠如(IDOR)/ SSRF /
CodeQL(SAST)/ gosec / govulncheck(SCA)/ Dependabot / Dependency Review / Secret Scanning と Push Protection

## 3. 背景知識

**演習の安全なルール**([security-labs/README.md](../../security-labs/README.md))

- 脆弱なコードは `security-labs/` に `.txt` で保管し、`main` ではビルド・解析しない
- 演習は `exercise/sec-*` ブランチの `lab-workspace/` にだけ展開する。**main にマージしない**(CI の Exercise Guard が失敗する)
- 実在の秘密・トークンを使わない。ネットワークに公開しない(テストは `httptest` の中だけで動く)

**Go で防ぎやすいもの・防げないもの**

| 種類 | Go の言語・標準ライブラリ | それでも起きる理由 |
|---|---|---|
| メモリ破壊(バッファオーバーフロー) | ほぼ防げる(境界の検査・GC。`unsafe` と cgo を除く) | — |
| ReDoS | `regexp` は RE2 なので起きない | — |
| SQL インジェクション | `database/sql` のプレースホルダ | `fmt.Sprintf` で SQL を組み立てると起きる |
| コマンドインジェクション | `exec.Command` は既定でシェルを介さない | `exec.Command("sh", "-c", ...)` と書くと起きる |
| パストラバーサル | `os.Root`(Go 1.24〜) | `filepath.Join` は `..` を解決するだけで、外に出ることを止めない |
| XSS | `html/template` は文脈に応じてエスケープ | `text/template` や `template.HTML` で起きる |
| 認可の欠如・情報漏洩・SSRF | 言語では防げない | 仕様・設計の問題 |

**ツール**

| ツール | 種類 | 何を見る |
|---|---|---|
| CodeQL | SAST | データの流れ(外部入力 → 危険な処理)。PR と main で実行し、Security → Code scanning に出る |
| gosec(golangci-lint) | SAST | Go のよくある危険な書き方(G101 秘密っぽい文字列・G204 コマンド・G304 ファイル・G112 タイムアウトの無いサーバーなど) |
| govulncheck | SCA | 依存(と Go 自体)の既知の脆弱性のうち、**実際に呼ばれるコード**にあるものだけを報告する(npm audit との違い) |
| Dependency Review | SCA | PR で追加・更新される依存の脆弱性 |
| Dependabot | 依存の更新 | Go モジュールと GitHub Actions の更新 PR |
| Secret Scanning / Push Protection | 秘密の検出 | push された秘密(public リポジトリは無料) |

## 4. 実装する機能

8つの演習を修正し、テストを通す。最低ライン: **01・04・07**。

```bash
go run ./scripts/lab status          # 一覧
go run ./scripts/lab start 01        # exercise/sec-01-sql-injection ブランチを作り、lab-workspace/ に展開
go run ./scripts/lab test 01         # 失敗する(= 脆弱)ことを確かめる
#  → lab-workspace/01-sql-injection/app.go を直す(security_test.go は変更しない)
go run ./scripts/lab test 01         # 全部通る
git add lab-workspace && git commit -m "lab: 01 を修正"
git push -u origin HEAD && gh pr create --draft --fill   # CodeQL の結果を見る(修正前のコミットでも見るとよい)
# 確認したら PR を閉じ、ブランチを消す。main にはマージしない
```

各演習の説明: [security-labs/README.md](../../security-labs/README.md)

あわせて、自分の starter で次を実行し、結果の読み方を確かめる。

```bash
go tool govulncheck -C starter ./...
golangci-lint run ./...     # starter/ で。gosec の指摘を読む(.golangci.yml はルートのものを使う)
```

### アラートを判断する(トリアージ)

ツールの指摘は「直す」だけでなく、「本当に危ないか」を判断して**理由を付けて閉じる**ことも多い。
`main` の CodeQL は、`reference/internal/httpapi/middleware.go` の `WithAccessLog` で、**`go/log-injection`(Medium)**を報告する(利用者が送ったパス `r.URL.Path` を、そのままログに書いている)。
自分のリポジトリの Security → Code scanning でこのアラートを開き、次の順で判断する。

1. **データの流れを読む**: アラートの「Show paths」で、外部入力(source)から危険な処理(sink)までの流れを確かめる
2. **攻撃を考える**: ログインジェクションは、改行などを入れて**偽のログの行**を作る攻撃。この流れで、偽の行を作れるか?
3. **実際の処理を調べる**: ログを書くのは `slog.JSONHandler`。値をどうエスケープするかを、ドキュメントとテストで確かめる
   (例: パスに改行 `%0A` を含めたリクエスト `/v1/repository-requests/a%0A%7B%22level%22:%22ERROR%22%7D` を `httptest` で送り、ログが1行のままかを見る)
4. **前提が変わったら?**: `slog.TextHandler` に替えたら安全か? ログを JSON ではなく、`fmt.Printf` で書いたら?
5. **閉じる**: 判断に合う理由を選び、コメントに根拠を書く

| 閉じる理由 | 使うとき |
|---|---|
| False positive | ツールの解析が誤っていて、実際には危なくない |
| Used in tests | テストのコードだけにある |
| Won't fix | 危ないが、直さないと判断した(理由と、どう補うかを書く) |

**注意**: 指摘を消すためだけのコード(効果のないエスケープなど)を足さない。「なぜ安全か」を説明できないまま閉じない。
判断が付かないときは、直す側に倒す。

## 5. 実装対象ファイル

`lab-workspace/<演習>/app.go`(`exercise/*` ブランチ)

## 6. 受け入れ条件

取り組んだ演習のテストがすべて通る。各演習で「CodeQL が検出した/しなかった理由」を説明できる。
`go/log-injection` のアラートを、根拠を書いたコメントを付けて閉じている(または、直す判断をして直している)。

## 7. テスト方法

`go run ./scripts/lab test <番号>`・`go run ./scripts/lab status`

## 8. 段階的なヒント

各演習の README に、ヒントと修正の方針がある。修正版の例は `security-labs/<演習>/solution/app.go.txt`(**最後の手段**)。

## 9. 発展課題

- 自分で新しい脆弱な例を作り、CodeQL の挙動を調べる(例: `text/template` で HTML を出す XSS)
- `govulncheck` が「依存には脆弱性があるが、呼んでいないので報告しない」例を作る
- `unsafe` を使ったコードを書き、`go vet` が何と言うかを見る

## 10. 完了後に理解しておくべきこと

1. プレースホルダで SQL インジェクションを防げるのはなぜ?
2. 許可リストと拒否リストの違いは? SSRF でホスト名の拒否リストが危険なのはなぜ?
3. CodeQL が検出できない脆弱性の例と、その理由は?
4. govulncheck と npm audit の違いは?
5. 秘密を push してしまったら、最初に何をする?
6. `go/log-injection` のアラートを閉じた理由は? その判断が成り立たなくなるのは、コードがどう変わったとき?
