# ADR-0005: GitHub クライアントと認証

- 状態: 採用
- 日付: 2026-11-30

## 決定

- `google/go-github` v93 を使い、`github.Client` インターフェース(このサービスが使う4つの操作だけ)で包む。本物は `github.REST`、テストとローカルは `github.Fake`
- `Client` は**生のエラー**(go-github のエラー型)をそのまま返し、分類(`Classify`)は呼び出し側(provision)で行う。分類のロジックを1か所に集め、Fake でも本物と同じ形のエラーを返す(`github.HTTPError`・`github.RateLimitError`)
- 認証は Fine-grained personal access token(`GITHUB_TOKEN`)。テスト用の Organization 専用・Administration(Read and write)と Metadata(Read-only)だけ・短い有効期限
- go-github も Functional Options(`gh.NewClient(gh.WithAuthToken(...))`)で設定する。課題09の教材として紹介する

## 採らなかった案

- `net/http` で自分で書く: HTTP クライアントを深く学べるが、課題が大きくなる。発展課題にする
- GitHub App: 本番ではこちらが望ましい(組織に紐づく・短命なトークン)。設定の手間が学習の焦点から外れるため、発展課題にする
