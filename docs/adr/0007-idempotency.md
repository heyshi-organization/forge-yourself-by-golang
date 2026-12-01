# ADR-0007: 冪等性の実現方法

- 状態: 採用
- 日付: 2026-11-30

TS版の [ADR-0007](https://github.com/heyshi-organization/forge-yourself-by-typescript/blob/main/docs/adr/0007-idempotency.md) と同じ設計。要点:

## 起こりうる失敗

```
(1) 要求を保存 → (2) PROCESSING にする → (3) GitHub に作成を依頼 → (4) 結果を保存
   ↑落ちる            ↑落ちる             ↑タイムアウト(作られたか不明)  ↑保存に失敗(GitHub では作成済み)
```

## 決定: Idempotency-Key + 状態機械 + 復旧(reconcile)

1. **受付**: `CreateOrGet` で、キーが無ければ PENDING で保存、あれば既存を返す(Memory はロック、SQLite はトランザクション + UNIQUE 制約)。
   内容のハッシュ(`domain.HashSpec`。topics の順番は無視)が違えば 422。同じ owner/name の処理中の要求は1件だけ(部分ユニークインデックス)→ 409
2. **再送**: SUCCEEDED / FAILED は前回の結果を返す(**FAILED も再実行しない**。やり直すなら新しいキー)。処理中でリース内なら 409 + Retry-After、リース切れなら復旧してから返す
3. **二重実行の防止**: `Transition(id, from, ...)` は compare-and-set(`UPDATE ... WHERE id = ? AND status = ?`)。GitHub を呼べるのは PENDING→PROCESSING に成功した1つだけ
4. **復旧**: リース(既定5分)を過ぎた PENDING は処理し直し、PROCESSING は GitHub を確かめる。
   作成日時が「処理の開始 − 60秒」以降なら今回作ったもの → SUCCEEDED。古ければ REPOSITORY_ALREADY_EXISTS。無ければ INTERRUPTED(作り直さない)
5. 処理と結果の保存は `context.WithoutCancel` で行い、クライアントの切断で中断しない(Go 版で追加)

## 受け入れるトレードオフ

- 「作成日時で判断」はヒューリスティック。時計のずれの範囲内に第三者が同名のリポジトリを作ると誤判定しうる
- 複数プロセスで同じ DB を使うと、リース切れ直後の復旧が競合しうる(GitHub を二重に呼ぶことはあっても、結果が二重に確定することはない)

## 結果

失敗点ごとにテストがある(`exercises/ex11/provision_test.go`・`exercises/ex13/idempotency_test.go`)。
