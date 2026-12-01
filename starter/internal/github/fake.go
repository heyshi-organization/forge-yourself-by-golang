package github

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	gh "github.com/google/go-github/v93/github"

	"example.com/rps/internal/clock"
	"example.com/rps/internal/domain"
)

// Op は Fake の操作の名前。
type Op string

// Fake の操作。
const (
	OpCreate Op = "create"
	OpGet    Op = "get"
	OpTopics Op = "topics"
	OpLogin  Op = "login"
)

// Failure は、Fake に起こさせる失敗の1回分。
type Failure struct {
	// Err は返すエラー。HTTPError で go-github と同じ形のエラーを作れる。
	Err error
	// ApplyFirst が true なら、操作を実行してから Err を返す
	// (「GitHub ではリポジトリが作られたが、応答が届かなかった」状況を再現する)。
	ApplyFirst bool
	// Hang が true なら、ctx が終わるまで応答しない(タイムアウトを再現する)。ApplyFirst と組み合わせられる。
	Hang bool
}

// Fake は、メモリ上で GitHub のふりをする Client。テストと、GITHUB_CLIENT=fake での動作確認に使う。
// 複数の goroutine から使ってよい。NewFake で作ること。
type Fake struct {
	mu       sync.Mutex
	login    string
	clock    clock.Clock
	repos    map[string]domain.GitHubRepository // キーは小文字の "owner/name"
	topics   map[string][]string
	nextID   int64
	failures map[Op][]Failure
	calls    map[Op]int
}

var _ Client = (*Fake)(nil)

// NewFake は、login を認証ユーザーとする Fake を作る。c が nil なら本物の時計を使う。
func NewFake(login string, c clock.Clock) *Fake {
	if c == nil {
		c = clock.System{}
	}
	return &Fake{
		login: login, clock: c, nextID: 1000,
		repos: map[string]domain.GitHubRepository{}, topics: map[string][]string{},
		failures: map[Op][]Failure{}, calls: map[Op]int{},
	}
}

// Script は、op の次の呼び出しから順に、fs の失敗を起こさせる(使い切ったら通常どおり動く)。
func (f *Fake) Script(op Op, fs ...Failure) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.failures[op] = append(f.failures[op], fs...)
}

// Seed は、既に存在するリポジトリを登録する(作成日時は createdAt)。
func (f *Fake) Seed(owner, name string, createdAt time.Time) domain.GitHubRepository {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.put(owner, name, createdAt)
}

// Calls は op が呼ばれた回数を返す。
func (f *Fake) Calls(op Op) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls[op]
}

// Repository は、登録されているリポジトリと topics を返す。
func (f *Fake) Repository(owner, name string) (domain.GitHubRepository, []string, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	r, ok := f.repos[key(owner, name)]
	return r, slices.Clone(f.topics[key(owner, name)]), ok
}

// RepositoryCount は登録されているリポジトリの数を返す。
func (f *Fake) RepositoryCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.repos)
}

func key(owner, name string) string { return strings.ToLower(owner + "/" + name) }

func (f *Fake) put(owner, name string, createdAt time.Time) domain.GitHubRepository {
	f.nextID++
	r := domain.GitHubRepository{
		ID: f.nextID, FullName: owner + "/" + name,
		HTMLURL: "https://github.com/" + owner + "/" + name, CreatedAt: createdAt.UTC().Truncate(time.Second),
	}
	f.repos[key(owner, name)] = r
	return r
}

// begin は呼び出し回数を数え、予定された失敗があれば取り出す。
func (f *Fake) begin(op Op) (Failure, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls[op]++
	queue := f.failures[op]
	if len(queue) == 0 {
		return Failure{}, false
	}
	f.failures[op] = queue[1:]
	return queue[0], true
}

// fail は予定された失敗を起こす。ApplyFirst なら apply を先に実行する。
func fail(ctx context.Context, fl Failure, apply func()) error {
	if fl.ApplyFirst {
		apply()
	}
	if fl.Hang {
		<-ctx.Done()
		if fl.Err == nil {
			return ctx.Err()
		}
	}
	return fl.Err
}

// CreateRepository は Client.CreateRepository を参照。
func (f *Fake) CreateRepository(ctx context.Context, spec domain.RepositorySpec) (domain.GitHubRepository, error) {
	var created domain.GitHubRepository
	create := func() error {
		f.mu.Lock()
		defer f.mu.Unlock()
		if _, ok := f.repos[key(spec.Owner, spec.Name)]; ok {
			return HTTPError(http.StatusUnprocessableEntity, "Repository creation failed.", nil, "name already exists on this account")
		}
		created = f.put(spec.Owner, spec.Name, f.clock.Now())
		return nil
	}
	if fl, ok := f.begin(OpCreate); ok {
		return domain.GitHubRepository{}, fail(ctx, fl, func() { _ = create() })
	}
	if err := ctx.Err(); err != nil {
		return domain.GitHubRepository{}, err
	}
	if err := create(); err != nil {
		return domain.GitHubRepository{}, err
	}
	return created, nil
}

// GetRepository は Client.GetRepository を参照。
func (f *Fake) GetRepository(ctx context.Context, owner, name string) (domain.GitHubRepository, bool, error) {
	if fl, ok := f.begin(OpGet); ok {
		return domain.GitHubRepository{}, false, fail(ctx, fl, func() {})
	}
	if err := ctx.Err(); err != nil {
		return domain.GitHubRepository{}, false, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	r, ok := f.repos[key(owner, name)]
	return r, ok, nil
}

// ReplaceTopics は Client.ReplaceTopics を参照。
func (f *Fake) ReplaceTopics(ctx context.Context, owner, name string, topics []string) error {
	apply := func() {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.topics[key(owner, name)] = slices.Clone(topics)
	}
	if fl, ok := f.begin(OpTopics); ok {
		return fail(ctx, fl, apply)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	f.mu.Lock()
	_, exists := f.repos[key(owner, name)]
	f.mu.Unlock()
	if !exists {
		return HTTPError(http.StatusNotFound, "Not Found", nil)
	}
	apply()
	return nil
}

// AuthenticatedLogin は Client.AuthenticatedLogin を参照。
func (f *Fake) AuthenticatedLogin(ctx context.Context) (string, error) {
	if fl, ok := f.begin(OpLogin); ok {
		return "", fail(ctx, fl, func() {})
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	return f.login, nil
}

// HTTPError は、go-github が HTTP のエラー応答を受けたときと同じ形のエラー(*gh.ErrorResponse)を作る。
// headers は応答ヘッダ(例: {"Retry-After": "30"})。details は errors[].message に入る文字列。
func HTTPError(status int, message string, headers map[string]string, details ...string) error {
	h := http.Header{}
	for k, v := range headers {
		h.Set(k, v)
	}
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, "https://api.github.com/fake", nil)
	resp := &http.Response{StatusCode: status, Status: strconv.Itoa(status) + " " + http.StatusText(status), Header: h, Request: req}
	e := &gh.ErrorResponse{Response: resp, Message: message}
	for _, d := range details {
		e.Errors = append(e.Errors, gh.Error{Resource: "Repository", Code: "custom", Field: "name", Message: d})
	}
	return e
}

// RateLimitError は、go-github がレート制限を検出したときと同じ形のエラー(*gh.RateLimitError)を作る。
func RateLimitError(reset time.Time) error {
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, "https://api.github.com/fake", nil)
	resp := &http.Response{StatusCode: http.StatusForbidden, Header: http.Header{}, Request: req}
	return &gh.RateLimitError{
		Rate:     gh.Rate{Limit: 5000, Remaining: 0, Reset: gh.Timestamp{Time: reset}},
		Response: resp,
		Message:  fmt.Sprintf("API rate limit exceeded (reset at %s)", reset.UTC().Format(time.RFC3339)),
	}
}
