// Package apperr は、アプリケーションが「想定している」エラーと、利用者に返すエラーの一覧(カタログ)。
//
// 利用者に返すのは Code と定型の Message だけ。内部の詳細(原因のエラー、GitHub の応答など)は
// Err と Detail に持ち、ログにだけ出す。
package apperr

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// Code はエラーの種類。API のレスポンスの error.code にそのまま出る。
type Code string

// エラーコードの一覧。
const (
	CodeValidation                  Code = "VALIDATION_ERROR"
	CodeIdempotencyKeyRequired      Code = "IDEMPOTENCY_KEY_REQUIRED"
	CodeIdempotencyKeyInvalid       Code = "IDEMPOTENCY_KEY_INVALID"
	CodeNotFound                    Code = "NOT_FOUND"
	CodeMethodNotAllowed            Code = "METHOD_NOT_ALLOWED"
	CodeUnsupportedMediaType        Code = "UNSUPPORTED_MEDIA_TYPE"
	CodePayloadTooLarge             Code = "PAYLOAD_TOO_LARGE"
	CodeIdempotencyKeyReused        Code = "IDEMPOTENCY_KEY_REUSED"
	CodeOwnerMismatch               Code = "OWNER_MISMATCH"
	CodeRequestInProgress           Code = "REQUEST_IN_PROGRESS"
	CodeRepositoryRequestInProgress Code = "REPOSITORY_REQUEST_IN_PROGRESS"
	CodeRepositoryAlreadyExists     Code = "REPOSITORY_ALREADY_EXISTS"
	CodeGitHubAuthFailed            Code = "GITHUB_AUTH_FAILED"
	CodeGitHubPermissionDenied      Code = "GITHUB_PERMISSION_DENIED"
	CodeGitHubRateLimited           Code = "GITHUB_RATE_LIMITED"
	CodeGitHubUnavailable           Code = "GITHUB_UNAVAILABLE"
	CodeGitHubTimeout               Code = "GITHUB_TIMEOUT"
	CodeGitHubRejected              Code = "GITHUB_REJECTED"
	CodeInterrupted                 Code = "INTERRUPTED"
	CodeInternal                    Code = "INTERNAL_ERROR"
)

type definition struct {
	status  int
	message string
}

// catalog は、コードごとの HTTP ステータスと、利用者に見せてよい定型文。
var catalog = map[Code]definition{
	CodeValidation:                  {http.StatusBadRequest, "入力値が不正です。"},
	CodeIdempotencyKeyRequired:      {http.StatusBadRequest, "Idempotency-Key ヘッダが必要です。"},
	CodeIdempotencyKeyInvalid:       {http.StatusBadRequest, "Idempotency-Key の形式が不正です。"},
	CodeNotFound:                    {http.StatusNotFound, "指定されたリソースが見つかりません。"},
	CodeMethodNotAllowed:            {http.StatusMethodNotAllowed, "このメソッドは使えません。"},
	CodeUnsupportedMediaType:        {http.StatusUnsupportedMediaType, "Content-Type は application/json にしてください。"},
	CodePayloadTooLarge:             {http.StatusRequestEntityTooLarge, "リクエストが大きすぎます。"},
	CodeIdempotencyKeyReused:        {http.StatusUnprocessableEntity, "同じ Idempotency-Key で異なる内容のリクエストが送信されました。"},
	CodeOwnerMismatch:               {http.StatusUnprocessableEntity, "ownerType が user の場合、owner はサービスの認証ユーザーと一致する必要があります。"},
	CodeRequestInProgress:           {http.StatusConflict, "同じリクエストを処理中です。しばらくしてから状態を確認してください。"},
	CodeRepositoryRequestInProgress: {http.StatusConflict, "同じリポジトリの作成要求を処理中です。"},
	CodeRepositoryAlreadyExists:     {http.StatusConflict, "同名のリポジトリがすでに存在します。"},
	CodeGitHubAuthFailed:            {http.StatusBadGateway, "GitHubへの認証に失敗しました。サービス管理者に連絡してください。"},
	CodeGitHubPermissionDenied:      {http.StatusBadGateway, "GitHubで必要な権限がありません。サービス管理者に連絡してください。"},
	CodeGitHubRateLimited:           {http.StatusServiceUnavailable, "GitHubのレート制限に達しました。しばらくしてから別の Idempotency-Key で再試行してください。"},
	CodeGitHubUnavailable:           {http.StatusServiceUnavailable, "GitHubが一時的に利用できません。しばらくしてから別の Idempotency-Key で再試行してください。"},
	CodeGitHubTimeout:               {http.StatusGatewayTimeout, "GitHubからの応答がタイムアウトしました。しばらくしてから別の Idempotency-Key で再試行してください。"},
	CodeGitHubRejected:              {http.StatusUnprocessableEntity, "GitHubが指定内容を受け付けませんでした。"},
	CodeInterrupted:                 {http.StatusInternalServerError, "処理が中断され、GitHub上にリポジトリが作成されていることを確認できませんでした。"},
	CodeInternal:                    {http.StatusInternalServerError, "内部エラーが発生しました。"},
}

// FieldIssue は入力エラーの1件。Message に入力値そのものは含めない。
type FieldIssue struct {
	Path    string `json:"path"`
	Message string `json:"message"`
}

// Error はアプリケーションが想定しているエラー。
type Error struct {
	Code Code
	// RequestID は、紐づく作成要求の ID(あれば)。
	RequestID string
	// Issues は入力エラーの詳細(VALIDATION_ERROR のとき)。
	Issues []FieldIssue
	// RetryAfter は、クライアントが再試行まで待つべき時間(0 なら指定なし)。
	RetryAfter time.Duration
	// Detail は内部ログ用の補足。利用者には返さない。
	Detail string
	// Err は原因のエラー。利用者には返さない。
	Err error
}

// @starter-begin ex04

// New は code の Error を作る。
func New(code Code) *Error {
	return &Error{Code: code}
}

// Wrap は、原因 err を持つ code の Error を作る。
func Wrap(code Code, err error) *Error {
	return &Error{Code: code, Err: err}
}

// Error は "CODE: Detail: 原因" の形の文字列を返す(空の部分は省く)。ログ用。
func (e *Error) Error() string {
	parts := []string{string(e.Code)}
	if e.Detail != "" {
		parts = append(parts, e.Detail)
	}
	if e.Err != nil {
		parts = append(parts, e.Err.Error())
	}
	return strings.Join(parts, ": ")
}

// Unwrap は原因のエラーを返す。これがあるので errors.Is / errors.As が原因までたどれる。
func (e *Error) Unwrap() error {
	return e.Err
}

// Is は、target が *Error で Code が同じなら true を返す。
// これにより errors.Is(err, apperr.New(apperr.CodeNotFound)) のように、コードで判定できる。
func (e *Error) Is(target error) bool {
	t, ok := target.(*Error)
	return ok && t.Code == e.Code
}

// Status は code の HTTP ステータスを返す。未知のコードなら 500。
func Status(code Code) int {
	if def, ok := catalog[code]; ok {
		return def.status
	}
	return http.StatusInternalServerError
}

// Message は code の、利用者に見せてよい定型文を返す。未知のコードなら INTERNAL_ERROR の文面。
func Message(code Code) string {
	if def, ok := catalog[code]; ok {
		return def.message
	}
	return catalog[CodeInternal].message
}

// Known は code がカタログにあるかを返す。
func Known(code Code) bool {
	_, ok := catalog[code]
	return ok
}

// CodeOf は err のコードを返す。
//   - nil なら ""
//   - err(またはそれがラップしているエラー)に *Error があれば、そのコード
//   - それ以外(想定外のエラー)は CodeInternal
func CodeOf(err error) Code {
	if err == nil {
		return ""
	}
	if e, ok := errors.AsType[*Error](err); ok {
		return e.Code
	}
	return CodeInternal
}

// FieldError は、1つの項目の入力エラー。複数の FieldError を errors.Join でまとめて扱う。
type FieldError struct {
	Path    string
	Message string
}

func (e *FieldError) Error() string {
	return fmt.Sprintf("%s: %s", e.Path, e.Message)
}

// Issues は err に含まれるすべての *FieldError を、見つかった順に FieldIssue にして返す。
// errors.Join でまとめたエラー(Unwrap() []error を持つ)や、%w でラップしたエラーの中もたどる。
// 1つも無ければ nil。
func Issues(err error) []FieldIssue {
	var issues []FieldIssue
	var walk func(error)
	walk = func(err error) {
		switch e := err.(type) { //nolint:errorlint // ラップの連鎖を自分でたどるので、ここでは型スイッチを使う
		case nil:
			return
		case *FieldError:
			issues = append(issues, FieldIssue{Path: e.Path, Message: e.Message})
		case interface{ Unwrap() []error }:
			for _, inner := range e.Unwrap() {
				walk(inner)
			}
		case interface{ Unwrap() error }:
			walk(e.Unwrap())
		}
	}
	walk(err)
	return issues
}

// Validation は、入力エラー(*FieldError を errors.Join でまとめたもの)を VALIDATION_ERROR にする。
// err が nil なら nil を返す。
//
// 注意: 戻り値の型は *Error ではなく error にしている。*Error 型の nil を error として返すと、
// 「nil でない error」になってしまう(nil インターフェースの罠)。
func Validation(err error) error {
	if err == nil {
		return nil
	}
	return &Error{Code: CodeValidation, Issues: Issues(err), Err: err}
}

// @starter-else
//| // TODO(ex04): docs/exercises/04-errors.md の仕様に従って実装する。
//|
//| // New は code の Error を作る。
//| func New(code Code) *Error {
//| 	panic(notimpl.Ex("04"))
//| }
//|
//| // Wrap は、原因 err を持つ code の Error を作る。
//| func Wrap(code Code, err error) *Error {
//| 	panic(notimpl.Ex("04"))
//| }
//|
//| // Error は "CODE: Detail: 原因" の形の文字列を返す(空の部分は省く)。ログ用。
//| func (e *Error) Error() string {
//| 	panic(notimpl.Ex("04"))
//| }
//|
//| // Unwrap は原因のエラーを返す。これがあるので errors.Is / errors.As が原因までたどれる。
//| func (e *Error) Unwrap() error {
//| 	panic(notimpl.Ex("04"))
//| }
//|
//| // Is は、target が *Error で Code が同じなら true を返す。
//| func (e *Error) Is(target error) bool {
//| 	panic(notimpl.Ex("04"))
//| }
//|
//| // Status は code の HTTP ステータスを返す。未知のコードなら 500。
//| func Status(code Code) int {
//| 	panic(notimpl.Ex("04"))
//| }
//|
//| // Message は code の、利用者に見せてよい定型文を返す。未知のコードなら INTERNAL_ERROR の文面。
//| func Message(code Code) string {
//| 	panic(notimpl.Ex("04"))
//| }
//|
//| // Known は code がカタログにあるかを返す。
//| func Known(code Code) bool {
//| 	panic(notimpl.Ex("04"))
//| }
//|
//| // CodeOf は err のコードを返す。
//| //   - nil なら ""
//| //   - err(またはそれがラップしているエラー)に *Error があれば、そのコード
//| //   - それ以外(想定外のエラー)は CodeInternal
//| func CodeOf(err error) Code {
//| 	panic(notimpl.Ex("04"))
//| }
//|
//| // FieldError は、1つの項目の入力エラー。複数の FieldError を errors.Join でまとめて扱う。
//| type FieldError struct {
//| 	Path    string
//| 	Message string
//| }
//|
//| func (e *FieldError) Error() string {
//| 	return fmt.Sprintf("%s: %s", e.Path, e.Message)
//| }
//|
//| // Issues は err に含まれるすべての *FieldError を、見つかった順に FieldIssue にして返す。
//| // errors.Join でまとめたエラー(Unwrap() []error を持つ)や、%w でラップしたエラーの中もたどる。
//| // 1つも無ければ nil。
//| func Issues(err error) []FieldIssue {
//| 	panic(notimpl.Ex("04"))
//| }
//|
//| // Validation は、入力エラー(*FieldError を errors.Join でまとめたもの)を VALIDATION_ERROR にする。
//| // err が nil なら nil を返す。戻り値の型を error にしている理由は課題文を参照。
//| func Validation(err error) error {
//| 	panic(notimpl.Ex("04"))
//| }
// @starter-end
