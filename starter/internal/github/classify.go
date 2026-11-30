package github

import (
	"time"

	"example.com/rps/internal/apperr"
	"example.com/rps/internal/notimpl"
)

// TODO(ex11): docs/exercises/11-external-api-and-logging.md の分類表に従って実装する。

// Classify は、Client が返した「生の」エラーを *APIError に分類する。
// now は、レート制限の解除時刻から待ち時間を計算するために使う。
// err が nil なら nil。どんなエラーでも panic せず、必ず *APIError を返すこと。
func Classify(err error, now time.Time) *APIError {
	panic(notimpl.Ex("11"))
}

// Retryable は、再試行してよい失敗かを返す。
// レート制限・一時的な障害・接続エラー・タイムアウトだけを再試行する。*APIError でなければ false。
func Retryable(err error) bool {
	panic(notimpl.Ex("11"))
}

// DelayHint は、*APIError に待ち時間の指示(RetryAfter > 0)があれば、それと true を返す。
func DelayHint(err error) (time.Duration, bool) {
	panic(notimpl.Ex("11"))
}

// ToCode は、失敗の種類を利用者に返すエラーコードに対応づける。
func ToCode(k Kind) apperr.Code {
	panic(notimpl.Ex("11"))
}
