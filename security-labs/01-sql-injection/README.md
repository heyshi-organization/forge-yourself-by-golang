# 演習01: SQL インジェクション

## 脆弱なコード

`GET /users?name=...` が、入力を `fmt.Sprintf` で SQL に埋め込んでいる。(`vulnerable/app.go.txt`。`go run ./scripts/lab start 01` で `lab-workspace/01-sql-injection/app.go` に展開される)

## 攻撃のシナリオ

`name=' OR '1'='1` を送ると、WHERE 句が `name = '' OR '1'='1'` になり、全ユーザー(管理者を含む)が返る。`UNION SELECT` で別のテーブルを読むこともできる。

まず `go run ./scripts/lab test 01` で、攻撃のテストが失敗する(= 脆弱)ことを確かめる。テスト(`security_test.go`)を読み、どんな攻撃を試しているかを理解する。

## 直し方

<details><summary>方針(自分で考えてから開く)</summary>

値は必ずプレースホルダ(`?`)で渡す: `db.QueryContext(ctx, "... WHERE name = ?", name)`。SQL の構造と値が別々に DB に渡るので、値が SQL として解釈されない。テーブル名や ORDER BY の列など、プレースホルダにできない部分は**許可リスト**から選ぶ。
</details>

修正版の例: `solution/app.go.txt`(**最後の手段**)。`security_test.go` は変更しない。

## CodeQL

検出される見込みが高い(`go/sql-injection`。HTTP の入力 → `QueryContext` の第2引数というデータの流れ)。**自分のドラフト PR で必ず確かめる**(修正前のコミットと、修正後のコミットで、アラートがどう変わるか)。

## Go との関係

`database/sql` 自体は安全な使い方を用意しているが、`fmt.Sprintf` で組み立てることを止めない。gosec の G201/G202 も、文字列の組み立てを警告する。

## 確認の問い

- この脆弱性は、どんな入力・どんな条件で起きる?
- 修正は、どの層(入力・処理・出力・設計)で防いでいる?
- ツール(CodeQL・gosec)が検出した/しなかった理由は?
