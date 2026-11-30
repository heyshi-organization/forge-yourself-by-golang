# 演習04: 入力値検証の不備(Mass Assignment)

## 脆弱なコード

`POST /signup` が、リクエストを保存用の `User`(`IsAdmin` を持つ)にそのまま読み込み、値も検証していない。(`vulnerable/app.go.txt`。`go run ./scripts/lab start 04` で `lab-workspace/04-input-validation/app.go` に展開される)

## 攻撃のシナリオ

`{"name":"m","email":"m@example.com","isAdmin":true}` で管理者になれる。空の名前や不正なメールアドレスも保存される。

まず `go run ./scripts/lab test 04` で、攻撃のテストが失敗する(= 脆弱)ことを確かめる。テスト(`security_test.go`)を読み、どんな攻撃を試しているかを理解する。

## 直し方

<details><summary>方針(自分で考えてから開く)</summary>

①**入力専用の型**(`signupInput`)に読み込む。②`json.RejectUnknownMembers(true)` で未知の項目を拒否する。③値を許可リストで検証する。④権限などはサーバーで決める。
</details>

修正版の例: `solution/app.go.txt`(**最後の手段**)。`security_test.go` は変更しない。

## CodeQL

検出されない見込み(「どの項目を受け付けるべきか」は仕様の問題で、危険な関数へのデータの流れではない)。**自分のドラフト PR で必ず確かめる**(修正前のコミットと、修正後のコミットで、アラートがどう変わるか)。

## Go との関係

Go の静的な型は「JSON の型が合っていること」しか保証しない。何を受け付けるかは自分で決める(課題07)。

## 確認の問い

- この脆弱性は、どんな入力・どんな条件で起きる?
- 修正は、どの層(入力・処理・出力・設計)で防いでいる?
- ツール(CodeQL・gosec)が検出した/しなかった理由は?
