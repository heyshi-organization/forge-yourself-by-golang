// Package github は GitHub API との境界。
// ビジネスロジック(provision・service)は Client インターフェースだけに依存し、
// 本物(go-github を使う REST)と Fake を差し替えられる。
package github

import (
	"context"
	"fmt"
	"time"

	"example.com/rps/internal/domain"
)

// Client は、このサービスが使う GitHub の操作。
// 失敗したときは、実装が返した「生の」エラー(go-github のエラー型など)をそのまま返す。
// 分類(Classify)は呼び出し側で行う。
type Client interface {
	// CreateRepository はリポジトリを作る。同名のリポジトリがあれば 422 のエラー。
	CreateRepository(ctx context.Context, spec domain.RepositorySpec) (domain.GitHubRepository, error)
	// GetRepository はリポジトリを取得する。存在しなければ (ゼロ値, false, nil)。
	GetRepository(ctx context.Context, owner, name string) (domain.GitHubRepository, bool, error)
	// ReplaceTopics は topics を丸ごと置き換える(何度実行しても結果が同じ = 冪等)。
	ReplaceTopics(ctx context.Context, owner, name string, topics []string) error
	// AuthenticatedLogin は、トークンの持ち主のログイン名を返す。
	AuthenticatedLogin(ctx context.Context) (string, error)
}

// Kind は GitHub API の失敗の種類。
type Kind int

// 失敗の種類。iota は 0 から始まる連番の定数を作る。
const (
	KindUnknown     Kind = iota // 分類できない
	KindAuth                    // 401: トークンが無効
	KindPermission              // 403: 権限不足
	KindRateLimit               // 403 / 429: レート制限
	KindConflict                // 422: 同名のリポジトリが存在する
	KindRejected                // 422 など: GitHub が内容を受け付けない
	KindNotFound                // 404
	KindUnavailable             // 5xx: GitHub 側の一時的な障害
	KindNetwork                 // 接続エラーなど(HTTP の応答が無い)
	KindTimeout                 // こちらで決めた時間内に応答が無い
)

var kindNames = [...]string{"unknown", "auth", "permission", "rate_limit", "conflict", "rejected", "not_found", "unavailable", "network", "timeout"}

func (k Kind) String() string {
	if int(k) < 0 || int(k) >= len(kindNames) {
		return fmt.Sprintf("Kind(%d)", int(k))
	}
	return kindNames[k]
}

// APIError は、GitHub API の失敗を分類したもの。
type APIError struct {
	Kind Kind
	// Status は HTTP ステータス(応答が無ければ 0)。
	Status int
	// RetryAfter は、レート制限のときに再試行まで待つべき時間(分からなければ 0)。
	RetryAfter time.Duration
	// Err は元のエラー。
	Err error
}

func (e *APIError) Error() string {
	if e.Status != 0 {
		return fmt.Sprintf("GitHub API エラー(%s, HTTP %d): %v", e.Kind, e.Status, e.Err)
	}
	return fmt.Sprintf("GitHub API エラー(%s): %v", e.Kind, e.Err)
}

func (e *APIError) Unwrap() error { return e.Err }

// Ambiguous は「結果が分からない」失敗かを返す。
// タイムアウト・接続エラー・5xx では、リクエストが GitHub に届いて、処理が終わっているかもしれない。
// この種の失敗の後に再試行して conflict が返っても、すぐに「他人が作った」とは断定できない。
func (e *APIError) Ambiguous() bool {
	switch e.Kind {
	case KindTimeout, KindNetwork, KindUnavailable, KindUnknown:
		return true
	default:
		return false
	}
}
