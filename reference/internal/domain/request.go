// Package domain は、リポジトリ作成要求(Provisioning Request)のドメインモデル。
// 標準ライブラリ以外には依存しない。
package domain

import (
	"errors"
	"fmt"
	"time"
)

// RequestStatus は作成要求の処理状態。
// string を元にした「定義型」なので、ただの string とは混ざらない(代入には変換が必要)。
type RequestStatus string

// 作成要求の状態。PENDING -> PROCESSING -> SUCCEEDED | FAILED の順に進む。
const (
	StatusPending    RequestStatus = "PENDING"
	StatusProcessing RequestStatus = "PROCESSING"
	StatusSucceeded  RequestStatus = "SUCCEEDED"
	StatusFailed     RequestStatus = "FAILED"
)

// AllStatuses は、すべての状態(表示や検証の順番の基準)。
var AllStatuses = []RequestStatus{StatusPending, StatusProcessing, StatusSucceeded, StatusFailed}

// Visibility はリポジトリの公開範囲。
type Visibility string

// 公開範囲。
const (
	VisibilityPublic  Visibility = "public"
	VisibilityPrivate Visibility = "private"
)

// OwnerType はリポジトリの所有者の種類。
type OwnerType string

// 所有者の種類。
const (
	OwnerUser         OwnerType = "user"
	OwnerOrganization OwnerType = "organization"
)

// RepositorySpec は、GitHub に作ってほしいリポジトリの仕様(入力値検証済み)。
type RepositorySpec struct {
	Owner     string
	OwnerType OwnerType
	Name      string
	// Description は省略できる。「省略」と「空文字」を区別するためにポインタにしている。
	Description *string
	Visibility  Visibility
	AutoInit    bool
	Topics      []string
}

// GitHubRepository は、GitHub 上に作成されたリポジトリの情報。
type GitHubRepository struct {
	ID       int64
	FullName string
	HTMLURL  string
	// CreatedAt は GitHub が記録した作成日時。「今回の処理で作られたか」の判定に使う。
	CreatedAt time.Time
}

// RequestError は、利用者に見せてよいエラー情報(内部の詳細は含めない)。
type RequestError struct {
	Code    string
	Message string
}

// RepositoryRequest は作成要求。
//
// Go には TypeScript の判別可能 Union 型がないため、状態ごとに意味のあるフィールドを
// 1つの構造体にまとめ、ポインタ(nil = 値がない)で表す。
// 「状態とフィールドの組み合わせ」が正しいかは Validate で検査する。
//
//	状態        StartedAt  FinishedAt  Repository  Error
//	PENDING     nil        nil         nil         nil
//	PROCESSING  あり       nil         nil         nil
//	SUCCEEDED   あり       あり        あり        nil
//	FAILED      あり       あり        nil         あり
type RepositoryRequest struct {
	ID             string
	IdempotencyKey string
	// RequestHash は Spec のハッシュ。同じ Idempotency-Key で内容が違う要求を検出するために使う。
	RequestHash string
	Spec        RepositorySpec
	Status      RequestStatus
	CreatedAt   time.Time
	UpdatedAt   time.Time
	StartedAt   *time.Time
	FinishedAt  *time.Time
	Repository  *GitHubRepository
	// Warnings は SUCCEEDED のときだけ意味を持つ(例: "TOPICS_NOT_APPLIED")。
	Warnings []string
	Error    *RequestError
}

// ErrInvalidRequest は、RepositoryRequest の状態とフィールドの組み合わせが不正なことを表す。
var ErrInvalidRequest = errors.New("作成要求の状態とフィールドの組み合わせが不正です")

// @starter-begin ex01

// Valid は s が定義済みの状態かどうかを返す。
func (s RequestStatus) Valid() bool {
	switch s {
	case StatusPending, StatusProcessing, StatusSucceeded, StatusFailed:
		return true
	default:
		return false
	}
}

// ParseRequestStatus は文字列を RequestStatus に変換する。未知の値ならエラー。
func ParseRequestStatus(s string) (RequestStatus, error) {
	status := RequestStatus(s)
	if !status.Valid() {
		return "", fmt.Errorf("未知の状態です: %q", s)
	}
	return status, nil
}

// Valid は v が定義済みの公開範囲かどうかを返す。
func (v Visibility) Valid() bool {
	return v == VisibilityPublic || v == VisibilityPrivate
}

// Valid は t が定義済みの所有者の種類かどうかを返す。
func (t OwnerType) Valid() bool {
	return t == OwnerUser || t == OwnerOrganization
}

// Validate は、状態ごとに「持っているはずのフィールド」を持っているかを検査する。
// 不正なら ErrInvalidRequest をラップしたエラーを返す。
func (r RepositoryRequest) Validate() error {
	invalid := func(reason string) error {
		return fmt.Errorf("%w: %s: %s", ErrInvalidRequest, r.Status, reason)
	}
	switch r.Status {
	case StatusPending:
		if r.StartedAt != nil || r.FinishedAt != nil || r.Repository != nil || r.Error != nil {
			return invalid("PENDING は開始前なので、StartedAt・FinishedAt・Repository・Error を持たない")
		}
	case StatusProcessing:
		if r.StartedAt == nil || r.FinishedAt != nil || r.Repository != nil || r.Error != nil {
			return invalid("PROCESSING は StartedAt だけを持つ")
		}
	case StatusSucceeded:
		if r.StartedAt == nil || r.FinishedAt == nil || r.Repository == nil || r.Error != nil {
			return invalid("SUCCEEDED は StartedAt・FinishedAt・Repository を持ち、Error を持たない")
		}
	case StatusFailed:
		if r.StartedAt == nil || r.FinishedAt == nil || r.Repository != nil || r.Error == nil {
			return invalid("FAILED は StartedAt・FinishedAt・Error を持ち、Repository を持たない")
		}
	default:
		return invalid("未知の状態")
	}
	return nil
}

// @starter-else
//| // TODO(ex01): docs/exercises/01-basics-and-types.md の仕様に従って実装する。
//|
//| // Valid は s が定義済みの状態かどうかを返す。
//| func (s RequestStatus) Valid() bool {
//| 	panic(notimpl.Ex("01"))
//| }
//|
//| // ParseRequestStatus は文字列を RequestStatus に変換する。未知の値ならエラー。
//| func ParseRequestStatus(s string) (RequestStatus, error) {
//| 	panic(notimpl.Ex("01"))
//| }
//|
//| // Valid は v が定義済みの公開範囲かどうかを返す。
//| func (v Visibility) Valid() bool {
//| 	panic(notimpl.Ex("01"))
//| }
//|
//| // Valid は t が定義済みの所有者の種類かどうかを返す。
//| func (t OwnerType) Valid() bool {
//| 	panic(notimpl.Ex("01"))
//| }
//|
//| // Validate は、状態ごとに「持っているはずのフィールド」を持っているかを検査する。
//| // 不正なら ErrInvalidRequest をラップしたエラーを返す。
//| func (r RepositoryRequest) Validate() error {
//| 	panic(notimpl.Ex("01"))
//| }
// @starter-end
