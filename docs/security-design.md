# セキュリティ設計

## 前提

- ローカル専用・認証なし。既定でループバック(127.0.0.1)にだけバインドする(`HOST` を変えるには `ALLOW_PUBLIC_BIND=true` が必要)
- リポジトリは public。コード・履歴・Issue・PR・Actions のログは、すべて誰でも見られる

## アプリケーション

| 脅威 | 対策 | 場所 |
|---|---|---|
| 不正な入力 | すべての入力を検証。`encoding/json/v2` で未知の項目・重複した項目・不正な UTF-8 を拒否。許可リストで形式を検査 | `input`・`domain/names.go` |
| Mass Assignment | 入力専用の型に読み込む | `input.createBody` |
| 巨大なボディ | `http.MaxBytesReader`(16KiB)・`MaxHeaderBytes`(64KiB) | `httpapi` |
| Slowloris | `http.Server` のタイムアウト(ReadHeader 5秒など) | `httpapi.NewServer` |
| SQL インジェクション | プレースホルダだけ。SQL を連結するのは定数と `?` の並びだけ | `store/sqlite.go` |
| コマンドインジェクション・パストラバーサル | アプリは外部コマンドもファイルの読み込みも行わない(演習で学ぶ) | `security-labs/` |
| エラー情報の漏洩 | 利用者には定型文と相関 ID だけ。詳細はログ | `apperr`・`httpapi.writeError` |
| ログへの秘密の出力 | `secret.String`(`LogValuer`)・キー名で隠す・値の形で隠す(`ReplaceAttr`) | `secret`・`logging` |
| ヘッダインジェクション | クライアントの `X-Correlation-Id` は形式を検査してから使う | `input.ValidCorrelationID` |
| 外部 API の無限の待ち | すべての呼び出しにタイムアウト。リトライは回数と待ち時間の上限つき | `retry`・`provision` |
| 二重作成 | Idempotency-Key・UNIQUE 制約・compare-and-set・reconcile | `service`・`store` |
| 応答のキャッシュ・MIME スニッフィング | `Cache-Control: no-store`・`X-Content-Type-Options: nosniff` | `httpapi` |

### 秘密情報

- GitHub のトークンは環境変数 `GITHUB_TOKEN` だけで受け取り、`secret.String` に入れる。表示しても `[REDACTED]`。中身は `Reveal()` でだけ取り出す(go-github に渡す1か所)
- `.env` は `.gitignore` 済み。`.env.example` にはダミーだけ
- 設定のエラーメッセージに値を含めない(`config.Load`)
- トークンは Fine-grained PAT で、**専用の Organization・必要な権限だけ・短い有効期限**にする([課題16](exercises/16-final-project.md))

## 開発プロセス(CI)

| 検査 | ツール | ゲート |
|---|---|---|
| SAST | CodeQL(`security-extended`)・gosec(golangci-lint) | CodeQL のアラート(Code scanning のルールで設定)・gosec は Lint の失敗 |
| SCA | govulncheck(呼ばれるコードの脆弱性)・Dependency Review(PR の依存の差分・High 以上) | 失敗でマージ不可 |
| 依存の更新 | Dependabot(gomod・github-actions。3日のクールダウン) | — |
| 依存の改ざん | `go mod verify`(go.sum とチェックサムデータベース) | 失敗でマージ不可 |
| 秘密 | GitHub Secret Scanning・Push Protection、`scripts/checksecrets` | Push Protection は push を拒否 |
| ワークフロー | 最小権限(`permissions: {}` + job ごと)・SHA 固定・`persist-credentials: false`・`env` 経由で値を渡す・`pull_request_target` を使わない | `go run ./scripts/exercise 15 -reference` |
| 演習コードの混入 | Exercise Guard(`exercise/*` ブランチと `lab-workspace/` をマージさせない) | 失敗でマージ不可 |

## セキュリティ演習

`security-labs/`。脆弱なコードは `.txt` で保管し、`main` ではビルド・解析しない。`exercise/*` ブランチの `lab-workspace/` にだけ展開する([ADR-0013](adr/0013-security-labs-isolation.md))。

## 秘密を push してしまったら

1. **まずその秘密を無効化・ローテーション**する(履歴を消すより先)
2. 影響(使われた形跡)を確かめる
3. 必要なら履歴から消す。ただし fork や GitHub のキャッシュに残りうるので、1 が最優先
