# 演習03: パストラバーサル

## 脆弱なコード

`GET /templates?name=...` が、`os.ReadFile(filepath.Join(baseDir, name))` でファイルを返す。(`vulnerable/app.go.txt`。`go run ./scripts/lab start 03` で `lab-workspace/03-path-traversal/app.go` に展開される)

## 攻撃のシナリオ

`name=../secret.txt` で、baseDir の外のファイルが読める。baseDir の中にシンボリックリンクがあれば、それをたどって外に出られる。絶対パスも試す。

まず `go run ./scripts/lab test 03` で、攻撃のテストが失敗する(= 脆弱)ことを確かめる。テスト(`security_test.go`)を読み、どんな攻撃を試しているかを理解する。

## 直し方

<details><summary>方針(自分で考えてから開く)</summary>

`os.OpenRoot(baseDir)` で得た `*os.Root` の `ReadFile(name)` を使う(Go 1.24〜)。`..` で外に出るパスや、外を指すシンボリックリンクをたどることを、OS のレベルで拒否する。`filepath.Clean` + 前方一致の検査は、シンボリックリンクを防げない。
</details>

修正版の例: `solution/app.go.txt`(**最後の手段**)。`security_test.go` は変更しない。

## CodeQL

検出される見込みが高い(`go/path-injection`)。**自分のドラフト PR で必ず確かめる**(修正前のコミットと、修正後のコミットで、アラートがどう変わるか)。

## Go との関係

`filepath.Join` は `..` を解決するだけで、外に出ることを止めない。`os.Root` は新しい API なので、古い記事には出てこない。

## 確認の問い

- この脆弱性は、どんな入力・どんな条件で起きる?
- 修正は、どの層(入力・処理・出力・設計)で防いでいる?
- ツール(CodeQL・gosec)が検出した/しなかった理由は?
