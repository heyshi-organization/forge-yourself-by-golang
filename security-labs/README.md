# セキュリティ演習(security-labs)

**意図的に脆弱なコード**を使って、脆弱性を理解し、修正し、CodeQL などのツールが**何を検出し、何を検出しないか**を学ぶ演習(課題14)。

> ⚠️ **安全のルール**
> - 脆弱なコードは `.txt` で保管し、`main` ではビルド・テスト・解析の対象にしない([ADR-0013](../docs/adr/0013-security-labs-isolation.md))
> - 演習は自分の **`exercise/*` ブランチ**の `lab-workspace/` にだけ展開する。**`main` にマージしない**(CI の Exercise Guard が失敗する)
> - **ネットワークに公開しない**。テストは `httptest` と偽の通信だけで動く。実際のサービスに攻撃を試さない
> - **実在の秘密・トークン・個人情報を使わない**(Secret Scanning の確認にも使わない)

## 演習一覧

| # | テーマ | CodeQL(見込み) | 学ぶこと |
|---|---|---|---|
| [01](01-sql-injection/README.md) | SQL インジェクション | 検出される見込み | プレースホルダ・許可リスト |
| [02](02-command-injection/README.md) | コマンドインジェクション | 検出される見込み | シェルを介さない・引数の配列 |
| [03](03-path-traversal/README.md) | パストラバーサル | 検出される見込み | `os.Root`・シンボリックリンク |
| [04](04-input-validation/README.md) | 入力値検証の不備(Mass Assignment) | 検出されない見込み | 入力専用の型・未知の項目の拒否 |
| [05](05-hardcoded-secret/README.md) | 秘密のハードコード | 検出されない見込み | 環境変数・起動時の検証・`hmac.Equal` |
| [06](06-error-disclosure/README.md) | エラー情報の過剰な公開 | 検出されない見込み | 利用者向け/内部向けの分離 |
| [07](07-broken-access-control/README.md) | 認可の欠如(IDOR) | 検出されない見込み | サーバー側で権限を確かめる |
| [08](08-ssrf/README.md) | SSRF | 検出される見込み | 許可リスト・リダイレクト |

**「見込み」は推測**。TS版で実測した結果(SQLi・コマンド・パス・SSRF は検出、他は検出なし)と、CodeQL の Go のクエリの一覧をもとにしている。
Go 版では、まだ実際の PR で測っていない。測ったら、この表を実測の結果で書き換えること。

## 進め方

```bash
go run ./scripts/lab start 01      # ブランチ exercise/sec-01-sql-injection を作り、lab-workspace/01-sql-injection/ に展開
go run ./scripts/lab test 01       # 失敗する(= 脆弱)ことを確認
#   → lab-workspace/01-sql-injection/app.go を修正(security_test.go は変更しない)
go run ./scripts/lab test 01       # 全部通る
git add lab-workspace && git commit -m "lab: 01 を修正" && git push -u origin HEAD
gh pr create --draft --fill        # ドラフト PR。CodeQL の結果を確認(Security → Code scanning、PR のチェック)
# 確認したら PR を閉じ、ブランチを削除する
git switch main && git branch -D exercise/sec-01-sql-injection && git push origin --delete exercise/sec-01-sql-injection
```

## 構成

```
security-labs/
├── go.mod, go.sum              # lab-workspace/ に展開するモジュールの元(SQLite のドライバなど)
└── NN-name/
    ├── README.md
    ├── vulnerable/app.go.txt   # 脆弱版(展開される)
    ├── solution/app.go.txt     # 修正版の例(最後の手段)
    └── security_test.go.txt    # 攻撃を試すテスト(変更しない)
```

教材の検査: `go run ./scripts/lab verify`(全演習で「脆弱版はテストが失敗し、修正版は通る」ことを確かめる。CI で実行)。
