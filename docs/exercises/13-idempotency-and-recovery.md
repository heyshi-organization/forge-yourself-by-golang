# 課題13: 冪等性と障害からの復旧

**週13** / 実装場所: `starter/internal/service/service.go`(`Submit`・`Recover`・`RecoverStale`)

## 1. 課題の目的

外部 API を含む処理で、**どの時点でプロセスが落ちても**、リポジトリの二重作成や状態の不整合が起きないようにする。
この課題が終わると、starter が**動くアプリ**になる。

## 2. 学習する概念

冪等性 / Idempotency-Key / 状態機械 / compare-and-set / 突き合わせ(reconcile)/ リース / 障害の注入 / 同時に届いた要求(goroutine と `-race`)/
並行数を制限した復旧(課題05の `conc.MapLimit`)

## 3. 背景知識

**冪等性**: 同じ操作を何回行っても、結果が1回行ったときと同じになること。ネットワークは不安定なので、クライアントは**再送する**。
再送されても二重に作らないために、クライアントは要求ごとに一意な `Idempotency-Key` を付ける。

**起こりうる失敗**([ADR-0007](../adr/0007-idempotency.md)の図を、**見る前に**自分で書き出すこと):

```
(1) 要求を保存 → (2) PROCESSING にする → (3) GitHub に作成を依頼 → (4) 結果を保存
   ↑落ちる            ↑落ちる             ↑タイムアウト(作られたか不明)  ↑保存に失敗(GitHub では作成済み)
```

**再送への応答**

| 保存済みの状態 | 再送への応答 |
|---|---|
| 無い | 保存して処理する |
| 同じキー・違う内容 | 422 IDEMPOTENCY_KEY_REUSED(キーの使い回しのバグ) |
| SUCCEEDED | 前回の結果(GitHub は呼ばない) |
| FAILED | **同じ失敗**(再実行しない。やり直すなら新しいキー) |
| PENDING / PROCESSING(リース内) | 409 REQUEST_IN_PROGRESS + Retry-After |
| PENDING / PROCESSING(リース切れ = 中断された) | 復旧してから応答する |

**復旧(Recover)**

- PENDING: まだ GitHub を呼んでいない → 普通に処理する
- PROCESSING: GitHub を呼んだかもしれない → **GitHub を確かめる**(`Reconcile`。課題11)。作り直さない

**同時に届いた要求**: 同じキーの要求が同時に届くと、両方が「まだ無い」と判断しうる。`CreateOrGet` は原子的(Memory はロック、SQLite はトランザクションと UNIQUE 制約)、
`PENDING → PROCESSING` は compare-and-set なので、**GitHub を呼べるのは1つだけ**になる。

## 4. 実装する機能

- `Submit(ctx, spec, key)` — 上の表のとおり。ハッシュは `domain.HashSpec`(課題03)
- `Recover(ctx, r)` — 上のとおり。結果の保存は課題09の `finalize`(自分で作ったもの)を使う
- `RecoverStale(ctx)` — リースより古い PENDING / PROCESSING を `FindStale` で探し、`conc.MapLimit` で並行数を制限して復旧する。1件の失敗で止めない(その要求は `"ERROR"`)

## 5. 実装対象ファイル

`starter/internal/service/service.go` の ex13 の部分。

## 6. 受け入れ条件

`exercises/ex13/idempotency_test.go` のテスト名。例: 「同時に同じキーで10回送っても、GitHub に作るのは1回だけ(-race で検査)」「GitHub では作れたが保存に失敗 → 再送でリース切れなら復旧して SUCCEEDED(作り直さない)」

## 7. テスト方法

```bash
go run ./scripts/exercise 13
# starter を動かす
cd starter && GITHUB_CLIENT=fake DB_PATH=./data/app.sqlite go run ./cmd/server
# 別のターミナルで
KEY=$(uuidgen)
for i in 1 2 3; do
  curl -s -X POST http://127.0.0.1:3000/v1/repository-requests -H 'Content-Type: application/json' -H "Idempotency-Key: $KEY" \
    -d '{"owner":"acme","ownerType":"organization","name":"hello","visibility":"private"}' -o /dev/null -w '%{http_code}\n'
done   # 201, 200, 200
```

## 8. 段階的なヒント

<details><summary>ヒント1</summary>

`Submit` の流れ: `CreateOrGet` → `created` なら `Process` → ハッシュが違えば REUSED → 終端状態ならそのまま返す → リース内なら IN_PROGRESS → リース切れなら `Recover`。
</details>

<details><summary>ヒント2</summary>

リース切れの判定: `r.UpdatedAt.Before(s.clock.Now().Add(-s.lease))`。時計は注入されたものを使う(テストで `Advance` できる)。
</details>

<details><summary>ヒント3</summary>

`RecoverStale` の fn は、エラーを返さずに `Outcome{ID, "ERROR"}` を返す(エラーを返すと MapLimit が残りを止めてしまう)。
</details>

## 9. 発展課題

- `POST /v1/repository-requests/{id}/retry`(FAILED をやり直す)を設計する。冪等性はどう保つ?
- 定期的に `RecoverStale` を動かす goroutine を足す(`time.Ticker` と ctx で止める)
- 複数のプロセスで同じ DB を使うと、何が起きうる?(リース切れ直後の復旧の競合)

## 10. 完了後に理解しておくべきこと

1. FAILED を再送で再実行しない理由は?
2. リースを短くしすぎると、何が起きる?
3. 「GitHub では作れたが DB の保存に失敗した」とき、どう復旧する?
4. 同時に2つ届いたとき、誰が勝つ? それを保証しているのはどこ?
