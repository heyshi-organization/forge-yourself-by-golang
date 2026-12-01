// 課題10: retry.Backoff と retry.Do のテストを、自分で書く(docs/exercises/10-testing.md)。
//
// 確認: go run ./scripts/exercise 10
// このテストを、完成形に「わざと入れたバグ(ミュータント)」に当てて、いくつ見つけられるかを数える。
// すべてのミュータントを見つけられたら合格。
package retry_test

import (
	"testing"
)

// TODO(ex10): 観点ごとにテストを書く。テーブル駆動テスト・t.Run・testing/synctest を使うこと。
//   - 正常系: 1回目で成功する / 何回か失敗してから成功する
//   - 回数: MaxAttempts 回で止まる。attempt は 1 始まり
//   - エラーの種類: 再試行しないエラー / 使い切ったときの *retry.ExhaustedError
//   - 待ち時間: Backoff の計算(指数・上限・乱数)、DelayHint、待ちすぎるときは諦める
//   - 副作用: OnRetry の呼ばれ方
//   - context: 待っている間のキャンセル

func TestRetry(t *testing.T) {
	t.Skip("TODO(ex10): このテストを消して、自分のテストを書く")
}
