package github

import (
	"context"
	"errors"
	"net/http"

	gh "github.com/google/go-github/v93/github"

	"example.com/rps/internal/domain"
	"example.com/rps/internal/secret"
)

// REST は go-github を使って本物の GitHub API を呼ぶ Client。
type REST struct {
	client *gh.Client
}

var _ Client = (*REST)(nil)

// NewREST はトークンを使う REST を作る。opts で go-github の設定を追加できる(テストでは接続先を差し替える)。
// go-github も「Functional Options」パターン(gh.WithAuthToken など)で設定を受け取る。
func NewREST(token secret.String, opts ...gh.ClientOptionsFunc) (*REST, error) {
	all := append([]gh.ClientOptionsFunc{
		gh.WithAuthToken(token.Reveal()),
		gh.WithUserAgent("forge-yourself-by-golang"),
	}, opts...)
	c, err := gh.NewClient(all...)
	if err != nil {
		return nil, err
	}
	return &REST{client: c}, nil
}

// CreateRepository は Client.CreateRepository を参照。
func (c *REST) CreateRepository(ctx context.Context, spec domain.RepositorySpec) (domain.GitHubRepository, error) {
	org := "" // 空なら、認証ユーザーのリポジトリとして作られる
	if spec.OwnerType == domain.OwnerOrganization {
		org = spec.Owner
	}
	req := gh.CreateRepositoryRequest{
		Name:        spec.Name,
		Description: spec.Description,
		Private:     new(spec.Visibility == domain.VisibilityPrivate), // Go 1.26 から new に式を渡せる
		AutoInit:    new(spec.AutoInit),
	}
	repo, _, err := c.client.Repositories.Create(ctx, org, req)
	if err != nil {
		return domain.GitHubRepository{}, err
	}
	return toDomain(repo), nil
}

// GetRepository は Client.GetRepository を参照。
func (c *REST) GetRepository(ctx context.Context, owner, name string) (domain.GitHubRepository, bool, error) {
	repo, _, err := c.client.Repositories.Get(ctx, owner, name)
	if err != nil {
		var e *gh.ErrorResponse
		if errors.As(err, &e) && e.Response != nil && e.Response.StatusCode == http.StatusNotFound {
			return domain.GitHubRepository{}, false, nil
		}
		return domain.GitHubRepository{}, false, err
	}
	return toDomain(repo), true, nil
}

// ReplaceTopics は Client.ReplaceTopics を参照。
func (c *REST) ReplaceTopics(ctx context.Context, owner, name string, topics []string) error {
	_, _, err := c.client.Repositories.ReplaceAllTopics(ctx, owner, name, topics)
	return err
}

// AuthenticatedLogin は Client.AuthenticatedLogin を参照。
func (c *REST) AuthenticatedLogin(ctx context.Context) (string, error) {
	user, _, err := c.client.Users.Get(ctx, "")
	if err != nil {
		return "", err
	}
	return user.GetLogin(), nil
}

func toDomain(r *gh.Repository) domain.GitHubRepository {
	return domain.GitHubRepository{
		ID:        r.GetID(),
		FullName:  r.GetFullName(),
		HTMLURL:   r.GetHTMLURL(),
		CreatedAt: r.GetCreatedAt().UTC(),
	}
}
