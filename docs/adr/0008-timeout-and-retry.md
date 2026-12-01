# ADR-0008: タイムアウトとリトライ

- 状態: 採用
- 日付: 2026-11-30

## 決定

- 1回の GitHub 呼び出しのタイムアウトは 10秒(`GITHUB_TIMEOUT`)。`retry.WithTimeout` は `context.WithTimeoutCause` で中断をお願いし、相手が ctx を無視しても時間どおりに戻る(goroutine はバッファ1の channel で後で終われる)
- リトライは最大4回(`GITHUB_MAX_ATTEMPTS`)、指数バックオフ + Full Jitter(初回 500ms・上限 10秒)
- 再試行するのは rate_limit・unavailable(5xx)・network・timeout だけ。auth・permission・conflict・rejected・not_found・unknown は再試行しない
- `Retry-After` / `X-RateLimit-Reset` があれば従う。待ち時間が上限(10秒)を超えるなら、待たずに諦めて 503 を返す(クライアントに任せる)
- 待っている間も ctx を見る(`time.Sleep` を使わない)
- テストは `testing/synctest` で時間を制御する(実際に待たない)

## 結果

最悪の応答時間はおよそ 10秒 × 4 + 待ち時間。HTTP サーバーの WriteTimeout(60秒)はこれより長くしている。
