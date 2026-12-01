// Package httpapi は HTTP API(net/http)。受け取る・検証する・サービスを呼ぶ・返す、だけを担当する。
package httpapi

import (
	"time"

	"example.com/rps/internal/domain"
)

// このファイルは最初から用意された部分(given)。ドメインの値を、API の JSON の形に変換する。

type specResource struct {
	Owner       string   `json:"owner"`
	OwnerType   string   `json:"ownerType"`
	Name        string   `json:"name"`
	Description *string  `json:"description"`
	Visibility  string   `json:"visibility"`
	AutoInit    bool     `json:"autoInit"`
	Topics      []string `json:"topics"`
}

type repositoryResource struct {
	ID       int64  `json:"id"`
	FullName string `json:"fullName"`
	HTMLURL  string `json:"htmlUrl"`
}

type errorResource struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// requestResource は作成要求の JSON。Idempotency-Key と RequestHash は返さない。
type requestResource struct {
	ID         string              `json:"id"`
	Status     string              `json:"status"`
	Spec       specResource        `json:"spec"`
	Repository *repositoryResource `json:"repository"`
	Warnings   []string            `json:"warnings"`
	Error      *errorResource      `json:"error"`
	CreatedAt  string              `json:"createdAt"`
	UpdatedAt  string              `json:"updatedAt"`
	StartedAt  *string             `json:"startedAt"`
	FinishedAt *string             `json:"finishedAt"`
}

type listResource struct {
	Items  []requestResource `json:"items"`
	Total  int               `json:"total"`
	Limit  int               `json:"limit"`
	Offset int               `json:"offset"`
}

func formatTime(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05.000Z07:00") }

func formatTimePtr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := formatTime(*t)
	return &s
}

func toResource(r domain.RepositoryRequest) requestResource {
	res := requestResource{
		ID:     r.ID,
		Status: string(r.Status),
		Spec: specResource{
			Owner: r.Spec.Owner, OwnerType: string(r.Spec.OwnerType), Name: r.Spec.Name,
			Description: r.Spec.Description, Visibility: string(r.Spec.Visibility), AutoInit: r.Spec.AutoInit,
			Topics: append([]string{}, r.Spec.Topics...),
		},
		Warnings:   append([]string{}, r.Warnings...),
		CreatedAt:  formatTime(r.CreatedAt),
		UpdatedAt:  formatTime(r.UpdatedAt),
		StartedAt:  formatTimePtr(r.StartedAt),
		FinishedAt: formatTimePtr(r.FinishedAt),
	}
	if r.Repository != nil {
		res.Repository = &repositoryResource{ID: r.Repository.ID, FullName: r.Repository.FullName, HTMLURL: r.Repository.HTMLURL}
	}
	if r.Error != nil {
		res.Error = &errorResource{Code: r.Error.Code, Message: r.Error.Message}
	}
	return res
}
