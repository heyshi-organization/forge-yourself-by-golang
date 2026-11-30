// Package input は、HTTP リクエストの入力(ボディ・ヘッダ・クエリ)を検証して、ドメインの値に変換する。
package input

import (
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"example.com/rps/internal/apperr"
	"example.com/rps/internal/domain"
	"example.com/rps/internal/store"
)

// MaxBodyBytes はリクエストボディの上限(16KiB)。
const MaxBodyBytes = 16 << 10

// createBody は POST /v1/repository-requests のボディ。
// 「項目が無い」と「ゼロ値(空文字・false)」を区別するために、ポインタにしている。
type createBody struct {
	Owner       *string  `json:"owner"`
	OwnerType   *string  `json:"ownerType"`
	Name        *string  `json:"name"`
	Visibility  *string  `json:"visibility"`
	Description *string  `json:"description"`
	AutoInit    *bool    `json:"autoInit"`
	Topics      []string `json:"topics"`
}

// @starter-begin ex07

// DecodeCreateRequest は、リクエストボディ(JSON)を読んで検証し、RepositorySpec を返す。
//
//   - encoding/json/v2 で読む。未知の項目・重複した項目・不正な UTF-8・JSON の後ろの余分なデータは拒否する
//   - 読み込みが http.MaxBytesReader の上限を超えたら CodePayloadTooLarge の *apperr.Error
//   - それ以外の問題は、すべての問題を集めて VALIDATION_ERROR(apperr.Validation)にする。
//     項目の型が違う・未知の項目は、その項目のパス("topics.0" など)を Path にする。
//     JSON として読めない場合は Path を "(body)" にする
//   - 項目の制約は docs/api-specification.md を参照。メッセージに入力値そのものを含めない
//   - Topics は省略・null なら長さ0のスライスにする
func DecodeCreateRequest(r io.Reader) (domain.RepositorySpec, error) {
	var body createBody
	if err := json.UnmarshalRead(r, &body, json.RejectUnknownMembers(true)); err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			return domain.RepositorySpec{}, apperr.New(apperr.CodePayloadTooLarge)
		}
		return domain.RepositorySpec{}, apperr.Validation(decodeIssue(err))
	}

	var errs []error
	issue := func(path, msg string) { errs = append(errs, &apperr.FieldError{Path: path, Message: msg}) }

	spec := domain.RepositorySpec{AutoInit: body.AutoInit != nil && *body.AutoInit, Topics: []string{}}
	switch {
	case body.Owner == nil:
		issue("owner", "必須です")
	case !domain.ValidOwner(*body.Owner):
		issue("owner", "英数字とハイフンで39文字以内にしてください(先頭・末尾・連続のハイフンは不可)")
	default:
		spec.Owner = *body.Owner
	}
	switch {
	case body.OwnerType == nil:
		issue("ownerType", "必須です")
	case !domain.OwnerType(*body.OwnerType).Valid():
		issue("ownerType", "user か organization にしてください")
	default:
		spec.OwnerType = domain.OwnerType(*body.OwnerType)
	}
	switch {
	case body.Name == nil:
		issue("name", "必須です")
	case !domain.ValidRepositoryName(*body.Name):
		issue("name", "1〜100文字の英数字・ . _ - にしてください(. と .. と .git で終わる名前は不可)")
	default:
		spec.Name = *body.Name
	}
	switch {
	case body.Visibility == nil:
		issue("visibility", "必須です")
	case !domain.Visibility(*body.Visibility).Valid():
		issue("visibility", "public か private にしてください")
	default:
		spec.Visibility = domain.Visibility(*body.Visibility)
	}
	if body.Description != nil {
		if domain.ValidDescription(*body.Description) {
			d := *body.Description
			spec.Description = &d
		} else {
			issue("description", "350文字以内で、制御文字を含めないでください")
		}
	}
	if len(body.Topics) > domain.MaxTopics {
		issue("topics", fmt.Sprintf("%d個以内にしてください", domain.MaxTopics))
	}
	for i, t := range body.Topics {
		if !domain.ValidTopic(t) {
			issue("topics."+strconv.Itoa(i), "英小文字・数字・ハイフンで50文字以内にしてください(先頭は英小文字か数字)")
		}
	}
	if domain.HasDuplicate(body.Topics) {
		issue("topics", "同じ topic を重複して指定できません")
	}
	if len(errs) > 0 {
		return domain.RepositorySpec{}, apperr.Validation(errors.Join(errs...))
	}
	spec.Topics = append(spec.Topics, body.Topics...)
	return spec, nil
}

// decodeIssue は、JSON の読み込みエラーを1つの FieldError にする。
func decodeIssue(err error) error {
	if e, ok := errors.AsType[*json.SemanticError](err); ok && e.JSONPointer != "" {
		path := pointerToPath(e.JSONPointer)
		if errors.Is(err, json.ErrUnknownName) {
			return &apperr.FieldError{Path: path, Message: "未知の項目です"}
		}
		return &apperr.FieldError{Path: path, Message: "型が違います"}
	}
	if e, ok := errors.AsType[*jsontext.SyntacticError](err); ok && errors.Is(err, jsontext.ErrDuplicateName) {
		return &apperr.FieldError{Path: pointerToPath(e.JSONPointer), Message: "同じ項目が重複しています"}
	}
	return &apperr.FieldError{Path: "(body)", Message: "JSON のオブジェクトとして解釈できません"}
}

// pointerToPath は JSON Pointer("/topics/0")を "topics.0" の形にする。
func pointerToPath(p jsontext.Pointer) string {
	return strings.ReplaceAll(strings.TrimPrefix(string(p), "/"), "/", ".")
}

// ValidateIdempotencyKey は Idempotency-Key ヘッダの値を検査する。
//   - 空なら CodeIdempotencyKeyRequired の *apperr.Error
//   - 8〜128文字の [A-Za-z0-9_-] でなければ CodeIdempotencyKeyInvalid の *apperr.Error
func ValidateIdempotencyKey(key string) error {
	if key == "" {
		return apperr.New(apperr.CodeIdempotencyKeyRequired)
	}
	if !matches(key, 8, 128, "_-") {
		return apperr.New(apperr.CodeIdempotencyKeyInvalid)
	}
	return nil
}

// ValidCorrelationID は、クライアントが送ってきた X-Correlation-Id をそのまま使ってよいかを返す。
// 8〜64文字の [A-Za-z0-9._-] だけを許す(ログやヘッダに不正な文字を入れさせない)。
func ValidCorrelationID(id string) bool {
	return matches(id, 8, 64, "._-")
}

func matches(s string, minLen, maxLen int, symbols string) bool {
	if len(s) < minLen || len(s) > maxLen {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		alnum := ('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z') || ('0' <= c && c <= '9')
		if !alnum && !strings.ContainsRune(symbols, rune(c)) {
			return false
		}
	}
	return true
}

// ParseListQuery は一覧のクエリ文字列を検査して ListFilter にする。
//   - limit: 1〜100 の整数(既定 20)。offset: 0〜1000000 の整数(既定 0)。status: 状態の名前(既定は全部)
//   - 上記以外のキー、同じキーの重複は VALIDATION_ERROR
//   - 問題はすべて集めて apperr.Validation で返す
func ParseListQuery(q url.Values) (store.ListFilter, error) {
	f := store.ListFilter{Limit: 20}
	var errs []error
	issue := func(path, msg string) { errs = append(errs, &apperr.FieldError{Path: path, Message: msg}) }

	for _, key := range slices.Sorted(maps.Keys(q)) { // マップの順番は毎回変わるので、並べてから見る
		values := q[key]
		if key != "limit" && key != "offset" && key != "status" {
			issue(key, "未知のクエリです")
		} else if len(values) > 1 {
			issue(key, "1回だけ指定してください")
		}
	}
	if v := q.Get("limit"); q.Has("limit") {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 100 {
			issue("limit", "1〜100 の整数にしてください")
		}
		f.Limit = n
	}
	if v := q.Get("offset"); q.Has("offset") {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 || n > 1_000_000 {
			issue("offset", "0〜1000000 の整数にしてください")
		}
		f.Offset = n
	}
	if v := q.Get("status"); q.Has("status") {
		s, err := domain.ParseRequestStatus(v)
		if err != nil {
			issue("status", "PENDING / PROCESSING / SUCCEEDED / FAILED のどれかにしてください")
		}
		f.Status = s
	}
	if len(errs) > 0 {
		return store.ListFilter{}, apperr.Validation(errors.Join(errs...))
	}
	return f, nil
}

// @starter-else
//| // TODO(ex07): docs/exercises/07-validation-and-config.md の仕様に従って実装する。
//|
//| // DecodeCreateRequest は、リクエストボディ(JSON)を読んで検証し、RepositorySpec を返す。
//| //
//| //   - encoding/json/v2 で読む。未知の項目・重複した項目・不正な UTF-8・JSON の後ろの余分なデータは拒否する
//| //   - 読み込みが http.MaxBytesReader の上限を超えたら CodePayloadTooLarge の *apperr.Error
//| //   - それ以外の問題は、すべての問題を集めて VALIDATION_ERROR(apperr.Validation)にする。
//| //     項目の型が違う・未知の項目は、その項目のパス("topics.0" など)を Path にする。
//| //     JSON として読めない場合は Path を "(body)" にする
//| //   - 項目の制約は docs/api-specification.md を参照。メッセージに入力値そのものを含めない
//| //   - Topics は省略・null なら長さ0のスライスにする
//| func DecodeCreateRequest(r io.Reader) (domain.RepositorySpec, error) {
//| 	var body createBody
//| 	_ = body
//| 	panic(notimpl.Ex("07"))
//| }
//|
//| // ValidateIdempotencyKey は Idempotency-Key ヘッダの値を検査する。
//| //   - 空なら CodeIdempotencyKeyRequired の *apperr.Error
//| //   - 8〜128文字の [A-Za-z0-9_-] でなければ CodeIdempotencyKeyInvalid の *apperr.Error
//| func ValidateIdempotencyKey(key string) error {
//| 	panic(notimpl.Ex("07"))
//| }
//|
//| // ValidCorrelationID は、クライアントが送ってきた X-Correlation-Id をそのまま使ってよいかを返す。
//| // 8〜64文字の [A-Za-z0-9._-] だけを許す(ログやヘッダに不正な文字を入れさせない)。
//| func ValidCorrelationID(id string) bool {
//| 	panic(notimpl.Ex("07"))
//| }
//|
//| // ParseListQuery は一覧のクエリ文字列を検査して ListFilter にする。
//| //   - limit: 1〜100 の整数(既定 20)。offset: 0〜1000000 の整数(既定 0)。status: 状態の名前(既定は全部)
//| //   - 上記以外のキー、同じキーの重複は VALIDATION_ERROR
//| //   - 問題はすべて集めて apperr.Validation で返す
//| func ParseListQuery(q url.Values) (store.ListFilter, error) {
//| 	panic(notimpl.Ex("07"))
//| }
// @starter-end
