# 演習08: SSRF(サーバーサイドリクエストフォージェリ)

## 脆弱なコード

`GET /preview?url=...` が、利用者が指定した URL にサーバーからアクセスしている。(`vulnerable/app.go.txt`。`go run ./scripts/lab start 08` で `lab-workspace/08-ssrf/app.go` に展開される)

## 攻撃のシナリオ

`http://169.254.169.254/`(クラウドのメタデータ。認証情報が取れることがある)や、社内のサービス(`http://localhost:8080/admin`)に、サーバーを踏み台にしてアクセスできる。許可されたホストからのリダイレクトで内部に飛ばすこともできる。

まず `go run ./scripts/lab test 08` で、攻撃のテストが失敗する(= 脆弱)ことを確かめる。テスト(`security_test.go`)を読み、どんな攻撃を試しているかを理解する。

## 直し方

<details><summary>方針(自分で考えてから開く)</summary>

①スキーム(https)とホストを**許可リスト**で検査する(拒否リストは、IP の別表記・DNS・リダイレクトで回避される)。②`http.Client.CheckRedirect` で、リダイレクト先も検査する。③URL の認証情報(`user@host`)やポートの指定を拒否する。④さらに強くするなら、接続時に解決した IP を検査する(`net.Dialer.Control`)。
</details>

修正版の例: `solution/app.go.txt`(**最後の手段**)。`security_test.go` は変更しない。

## CodeQL

検出される見込みが高い(`go/request-forgery`)。**自分のドラフト PR で必ず確かめる**(修正前のコミットと、修正後のコミットで、アラートがどう変わるか)。

## Go との関係

言語では防げない。`net/http` の既定のクライアントは、リダイレクトを10回まで自動でたどる。

## 確認の問い

- この脆弱性は、どんな入力・どんな条件で起きる?
- 修正は、どの層(入力・処理・出力・設計)で防いでいる?
- ツール(CodeQL・gosec)が検出した/しなかった理由は?
