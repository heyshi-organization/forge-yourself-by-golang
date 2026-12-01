package domain

import (
	"fmt"

	"example.com/rps/internal/notimpl"
)

// InvalidTransitionError は、許されない状態遷移を表す。
type InvalidTransitionError struct {
	From RequestStatus
	To   RequestStatus
}

func (e *InvalidTransitionError) Error() string {
	return fmt.Sprintf("不正な状態遷移です: %s -> %s", e.From, e.To)
}

// TODO(ex01): 状態遷移を実装する。PENDING -> PROCESSING -> SUCCEEDED | FAILED のみ許可。

// CanTransition は from から to へ遷移できるかを返す。未知の状態なら false。
func CanTransition(from, to RequestStatus) bool {
	panic(notimpl.Ex("01"))
}

// IsTerminal は、これ以上遷移しない状態(SUCCEEDED / FAILED)かどうかを返す。
// 未知の状態は終端ではない(false)。
func IsTerminal(s RequestStatus) bool {
	panic(notimpl.Ex("01"))
}

// CheckTransition は、遷移できなければ *InvalidTransitionError を返す。遷移できれば nil。
func CheckTransition(from, to RequestStatus) error {
	panic(notimpl.Ex("01"))
}
