# 演習02: コマンドインジェクション

## 脆弱なコード

`GET /greet?name=...` が、`exec.Command("sh", "-c", "echo hello "+name)` でシェルに入力を渡している。(`vulnerable/app.go.txt`。`go run ./scripts/lab start 02` で `lab-workspace/02-command-injection/app.go` に展開される)

## 攻撃のシナリオ

`name=x; echo PWNED` や `$(...)` で、任意のコマンドを実行できる(サーバーの権限で)。

まず `go run ./scripts/lab test 02` で、攻撃のテストが失敗する(= 脆弱)ことを確かめる。テスト(`security_test.go`)を読み、どんな攻撃を試しているかを理解する。

## 直し方

<details><summary>方針(自分で考えてから開く)</summary>

①シェルを介さず、`exec.Command("echo", "hello", name)` のように**引数を1つずつ**渡す(`name` は1つの引数にしかならない)。②入力を許可リストで検査する。③そもそも外部コマンドを使わずに済まないか考える。
</details>

修正版の例: `solution/app.go.txt`(**最後の手段**)。`security_test.go` は変更しない。

## CodeQL

検出される見込みが高い(`go/command-injection`)。**自分のドラフト PR で必ず確かめる**(修正前のコミットと、修正後のコミットで、アラートがどう変わるか)。

## Go との関係

Go の `exec.Command` は**既定でシェルを介さない**ので、普通に書けば安全。`sh -c` と書いたときだけ起きる。gosec の G204 は変数を引数に使う `exec.Command` を警告する(誤検知も多い)。

## 確認の問い

- この脆弱性は、どんな入力・どんな条件で起きる?
- 修正は、どの層(入力・処理・出力・設計)で防いでいる?
- ツール(CodeQL・gosec)が検出した/しなかった理由は?
