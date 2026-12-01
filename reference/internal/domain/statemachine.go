package domain

import "fmt"

// InvalidTransitionError は、許されない状態遷移を表す。
type InvalidTransitionError struct {
	From RequestStatus
	To   RequestStatus
}

func (e *InvalidTransitionError) Error() string {
	return fmt.Sprintf("不正な状態遷移です: %s -> %s", e.From, e.To)
}

// @starter-begin ex01

// allowedTransitions は許される遷移の一覧。ここに無い遷移はすべて不正。
// マップの値に空のスライスを置くことで「終端状態」も表している。
var allowedTransitions = map[RequestStatus][]RequestStatus{
	StatusPending:    {StatusProcessing},
	StatusProcessing: {StatusSucceeded, StatusFailed},
	StatusSucceeded:  {},
	StatusFailed:     {},
}

// CanTransition は from から to へ遷移できるかを返す。未知の状態なら false。
func CanTransition(from, to RequestStatus) bool {
	for _, next := range allowedTransitions[from] {
		if next == to {
			return true
		}
	}
	return false
}

// IsTerminal は、これ以上遷移しない状態(SUCCEEDED / FAILED)かどうかを返す。
// 未知の状態は終端ではない(false)。
func IsTerminal(s RequestStatus) bool {
	next, ok := allowedTransitions[s]
	return ok && len(next) == 0
}

// CheckTransition は、遷移できなければ *InvalidTransitionError を返す。遷移できれば nil。
func CheckTransition(from, to RequestStatus) error {
	if !CanTransition(from, to) {
		return &InvalidTransitionError{From: from, To: to}
	}
	return nil
}

// @starter-else
//| // TODO(ex01): 状態遷移を実装する。PENDING -> PROCESSING -> SUCCEEDED | FAILED のみ許可。
//|
//| // CanTransition は from から to へ遷移できるかを返す。未知の状態なら false。
//| func CanTransition(from, to RequestStatus) bool {
//| 	panic(notimpl.Ex("01"))
//| }
//|
//| // IsTerminal は、これ以上遷移しない状態(SUCCEEDED / FAILED)かどうかを返す。
//| // 未知の状態は終端ではない(false)。
//| func IsTerminal(s RequestStatus) bool {
//| 	panic(notimpl.Ex("01"))
//| }
//|
//| // CheckTransition は、遷移できなければ *InvalidTransitionError を返す。遷移できれば nil。
//| func CheckTransition(from, to RequestStatus) error {
//| 	panic(notimpl.Ex("01"))
//| }
// @starter-end
