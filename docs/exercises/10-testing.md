# 課題10: テストとベンチマーク

**週10** / 実装場所: `starter/internal/retry/retry_learner_test.go`、`starter/internal/domain/names_fuzz_test.go`(**テストを自分で書く**)

## 1. 課題の目的

これまでは用意されたテストに合わせて実装してきた。この課題では逆に、**バグを見つけられるテスト**を自分で設計して書く。
書いたテストの強さは**ミューテーション検査**で測る: 完成形の `retry.go` に12個のバグ(ミュータント)を1つずつ入れ、あなたのテストが失敗する(= バグを見つける)かを調べる。

## 2. 学習する概念

`go test` / テーブル駆動テスト / `t.Run`(サブテスト)・`t.Parallel`・`t.Cleanup`・`t.Helper`・`t.TempDir` / Fake・Stub・Mock の使い分け /
`testing/synctest`(時間を制御する)/ Fuzzing(`go test -fuzz`)/ ベンチマーク(`testing.B`・`b.Loop`, Go 1.24)/ Example テスト /
カバレッジ(`-cover`・`-coverprofile`・`go tool cover -html`)とその限界 / ミューテーションテスト / `-race`

## 3. 背景知識

**テーブル駆動テスト**: Go で最もよく使う書き方。入力と期待値の表をループで回す。

```go
cases := []struct {
	name    string
	attempt int
	want    time.Duration
}{
	{"1回目", 1, 50 * time.Millisecond},
	{"上限で頭打ち", 100, 500 * time.Millisecond},
}
for _, c := range cases {
	t.Run(c.name, func(t *testing.T) {
		if got := retry.Backoff(c.attempt, policy, half); got != c.want {
			t.Errorf("got %v, want %v", got, c.want)
		}
	})
}
```

**アサーションライブラリ**: Go の標準には `assert` が無い。`if got != want { t.Errorf(...) }` と書く。testify などを使うチームも多いが、
このプロジェクトは標準だけで書く([ADR-0011](../adr/0011-testing-strategy.md))。比較には `slices.Equal`・`maps.Equal`・`reflect.DeepEqual` を使い分ける。

**Fake・Stub・Mock**: Go では、インターフェースを満たす**手書きの Fake**(`github.Fake`・`store.Memory`)が好まれる。
「何回呼ばれたか」を検証する Mock は、テストが実装の内部に依存しやすい。**結果(状態)を検証する**のを優先する。

**synctest**: `synctest.Test(t, func(t *testing.T) { ... })` の中では、時計が偽物になり、すべての goroutine が止まると時間が進む。
`retry.Do` の待ち時間を、実際に待たずに**正確に**検証できる(`time.Since(start) == 350*time.Millisecond`)。

**Fuzzing**: ランダムに入力を変えながら関数を呼び、「どんな入力でも成り立つ性質」が破れる入力を探す(TS版の Property-based testing に相当)。

```go
func FuzzValidRepositoryName(f *testing.F) {
	f.Add("hello")                       // 種
	f.Fuzz(func(t *testing.T, name string) {
		if domain.ValidRepositoryName(name) && strings.HasSuffix(name, ".git") {
			t.Fatalf("...")              // 性質が破れた
		}
	})
}
```

失敗した入力は `testdata/fuzz/` に保存され、以後は普通のテストとして毎回実行される。

**ベンチマーク**:

```go
func BenchmarkHashSpec(b *testing.B) {
	spec := ...
	for b.Loop() {          // Go 1.24〜。準備の時間を測らず、最適化で消されにくい
		domain.HashSpec(spec)
	}
}
// go test -bench . -benchmem ./internal/domain
```

**カバレッジの限界**: 「その行を通ったか」しか分からない。`if attempt >= max` を `>` に変えても、同じ行を通るのでカバレッジは変わらない。
**ミューテーションテスト**は、コードを少し壊して、テストが気づくかを調べる。

## 4. 実装する機能

1. `starter/internal/retry/retry_learner_test.go` に、`retry.Backoff` と `retry.Do` のテストを書く(`package retry_test`。公開された API だけを使う)
   - 観点は雛形のコメントを参考に、自分で洗い出す
2. `starter/internal/domain/names_fuzz_test.go` の `FuzzValidRepositoryName` に、性質を書く(課題02が終わっていること)
3. (最低ラインの外)`domain.HashSpec` か `ValidRepositoryName` のベンチマークを書き、`-benchmem` の結果を読む

## 5. 実装対象ファイル

上の2つのテストファイル(と、任意のベンチマーク)。

## 6. 受け入れ条件

```bash
go run ./scripts/exercise 10
```

- あなたのテストが、**正しい実装(reference)で通る**こと
- 12個のミュータントを**すべて検出**すること(見逃したものは、ヒントが表示される)
- Fuzz テストが5秒間、失敗しないこと

## 7. テスト方法

```bash
go run ./scripts/exercise 10                         # ミューテーション検査 + Fuzz
cd starter && go test -run TestRetry -v ./internal/retry   # 自分のテストを starter の実装で動かす
go test -cover ./internal/retry                       # カバレッジ
go test -coverprofile=c.out ./internal/retry && go tool cover -html=c.out
```

## 8. 段階的なヒント

<details><summary>ヒント1</summary>

1つのテストで1つのことを確かめる。「回数」「待ち時間」「エラーの種類」「コールバック」「キャンセル」を別々のテストにすると、見逃しの原因が分かりやすい。
</details>

<details><summary>ヒント2</summary>

- 乱数は `Random: func() float64 { return 1 }` などに固定すると、待ち時間が決まる(0 にすると Jitter の有無が区別できない)
- 試行番号は、fn に渡された `attempt` をスライスに記録して確かめる
- 「元のエラーそのもの」は `err == perm`(ラップされていないこと)、「最後のエラー」は `errors.Is(err, last)` で確かめる
</details>

<details><summary>ヒント3</summary>

キャンセルのテスト:

```go
synctest.Test(t, func(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(10*time.Millisecond, cancel)
	start := time.Now()
	_, err := retry.Do(ctx, retry.Options{Policy: retry.Policy{MaxAttempts: 3, BaseDelay: time.Second, MaxDelay: time.Second}, ...}, ...)
	// 1秒待たずに、10ms で戻っていること
})
```
</details>

## 9. 発展課題

- `conc.MapLimit` や `store.Memory` に、自分でミュータントを考えて入れ、テストが検出できるか試す
- `Example` テスト(`func ExampleBackoff()` と `// Output:`)を書き、`go doc` に表示されることを確かめる
- `t.Parallel()` を付けて、テスト全体の時間がどう変わるかを見る(共有している変数があると `-race` で検出される)
- `go test -fuzz` で見つかった入力が `testdata/fuzz/` に保存される様子を、わざとバグを入れて確かめる

## 10. 完了後に理解しておくべきこと

1. カバレッジ 100% でもバグを見逃すのはなぜ?
2. 呼ばれ方(Mock)と結果(状態)、どちらを検証することを優先する?
3. テストが実装の内部に依存しすぎると、何が困る?
4. Fuzz テストで「性質」を見つけるコツは?
5. `synctest` を使わずに、待ち時間を検証するとしたら、どんな方法がある? その欠点は?
