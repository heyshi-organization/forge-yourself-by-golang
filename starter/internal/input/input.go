// Package input は、HTTP リクエストの入力(ボディ・ヘッダ・クエリ)を検証して、ドメインの値に変換する。
package input

import (
	"io"
	"net/url"

	"example.com/rps/internal/domain"
	"example.com/rps/internal/notimpl"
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

// TODO(ex07): docs/exercises/07-validation-and-config.md の仕様に従って実装する。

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
	_ = body
	panic(notimpl.Ex("07"))
}

// ValidateIdempotencyKey は Idempotency-Key ヘッダの値を検査する。
//   - 空なら CodeIdempotencyKeyRequired の *apperr.Error
//   - 8〜128文字の [A-Za-z0-9_-] でなければ CodeIdempotencyKeyInvalid の *apperr.Error
func ValidateIdempotencyKey(key string) error {
	panic(notimpl.Ex("07"))
}

// ValidCorrelationID は、クライアントが送ってきた X-Correlation-Id をそのまま使ってよいかを返す。
// 8〜64文字の [A-Za-z0-9._-] だけを許す(ログやヘッダに不正な文字を入れさせない)。
func ValidCorrelationID(id string) bool {
	panic(notimpl.Ex("07"))
}

// ParseListQuery は一覧のクエリ文字列を検査して ListFilter にする。
//   - limit: 1〜100 の整数(既定 20)。offset: 0〜1000000 の整数(既定 0)。status: 状態の名前(既定は全部)
//   - 上記以外のキー、同じキーの重複は VALIDATION_ERROR
//   - 問題はすべて集めて apperr.Validation で返す
func ParseListQuery(q url.Values) (store.ListFilter, error) {
	panic(notimpl.Ex("07"))
}
