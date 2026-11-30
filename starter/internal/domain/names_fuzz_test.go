// 課題10: ValidRepositoryName の Fuzz テストを書く(docs/exercises/10-testing.md)。
//
// 実行: cd starter && go test -run '^$' -fuzz '^FuzzValidRepositoryName$' -fuzztime 10s ./internal/domain
package domain_test

import (
	"testing"
)

func FuzzValidRepositoryName(f *testing.F) {
	// TODO(ex10): f.Add で「種」になる入力を足す(正しい名前・境界の名前・不正な名前)
	f.Add("hello")

	f.Fuzz(func(t *testing.T, name string) {
		// TODO(ex10): どんな入力でも成り立つ「性質」を確かめる。例:
		//   - panic しない
		//   - true なら、長さが 1〜100 バイトで、使える文字だけでできている
		//   - true なら、".git" で終わらない
		t.Skip("TODO(ex10): 性質を書いたら、この行を消す")
	})
}
