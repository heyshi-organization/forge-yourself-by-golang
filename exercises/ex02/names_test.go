//forge:target internal/domain

package domain_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/rps/internal/domain"
)

func TestEx02_ValidOwner(t *testing.T) {
	cases := map[string]bool{
		"acme": true, "a": true, "A-1": true, "my-org-2": true, strings.Repeat("a", 39): true,
		"": false, strings.Repeat("a", 40): false, "-acme": false, "acme-": false, "ac--me": false,
		"ac_me": false, "ac.me": false, "acmé": false, "ac me": false,
	}
	for in, want := range cases {
		if got := domain.ValidOwner(in); got != want {
			t.Errorf("ValidOwner(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestEx02_ValidRepositoryName(t *testing.T) {
	cases := map[string]bool{
		"hello": true, "Hello.World_1-2": true, "a": true, ".github": true, "..x": true, strings.Repeat("a", 100): true,
		"": false, strings.Repeat("a", 101): false, ".": false, "..": false, "repo.git": false, "repo.GIT": false,
		"a b": false, "a/b": false, "日本語": false, "repo\x00": false,
	}
	for in, want := range cases {
		if got := domain.ValidRepositoryName(in); got != want {
			t.Errorf("ValidRepositoryName(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestEx02_ValidTopic(t *testing.T) {
	cases := map[string]bool{
		"go": true, "a": true, "0day": true, "go-lang": true, strings.Repeat("a", 50): true,
		"": false, strings.Repeat("a", 51): false, "-go": false, "Go": false, "go_lang": false, "go lang": false,
	}
	for in, want := range cases {
		if got := domain.ValidTopic(in); got != want {
			t.Errorf("ValidTopic(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestEx02_ValidDescription(t *testing.T) {
	cases := map[string]bool{
		"":                       true,
		"説明です":                   true,
		strings.Repeat("あ", 350): true, // 350文字(バイト数は 1050)
		strings.Repeat("あ", 351): false,
		"改行\nを含む":                false,
		"タブ\tを含む":                false,
		"DEL\x7fを含む":             false,
		"C1制御文字\u0085を含む":        false,
		"不正な UTF-8 \xff":         false,
		"絵文字👍はOK(1文字として数える)": true,
	}
	for in, want := range cases {
		if got := domain.ValidDescription(in); got != want {
			t.Errorf("ValidDescription(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestEx02_SortedTopics(t *testing.T) {
	t.Run("並べ替えた新しいスライスを返し、引数は変更しない", func(t *testing.T) {
		in := []string{"c", "a", "b"}
		got := domain.SortedTopics(in)
		if !slices.Equal(got, []string{"a", "b", "c"}) {
			t.Fatalf("got %v", got)
		}
		if !slices.Equal(in, []string{"c", "a", "b"}) {
			t.Fatalf("引数が変更された: %v", in)
		}
	})
	t.Run("結果を書き換えても引数に影響しない(配列を共有しない)", func(t *testing.T) {
		in := make([]string, 2, 10) // cap に余裕があっても共有しないこと
		in[0], in[1] = "a", "b"
		got := domain.SortedTopics(in)
		got[0] = "changed"
		if in[0] != "a" {
			t.Fatal("配列を共有している")
		}
	})
	t.Run("nil でも長さ0の nil でないスライスを返す", func(t *testing.T) {
		got := domain.SortedTopics(nil)
		if got == nil || len(got) != 0 {
			t.Fatalf("got %#v", got)
		}
	})
}

func TestEx02_HasDuplicate(t *testing.T) {
	if domain.HasDuplicate([]string{"a", "b"}) || !domain.HasDuplicate([]string{"a", "b", "a"}) {
		t.Error("string で正しく判定できない")
	}
	if domain.HasDuplicate([]int{}) || domain.HasDuplicate[int](nil) || !domain.HasDuplicate([]int{1, 2, 3, 2}) {
		t.Error("int で正しく判定できない(ジェネリクスで任意の comparable な型に使えること)")
	}
}

func TestEx02_Clone(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	desc := "説明"
	orig := domain.RepositoryRequest{
		ID: "r1", Status: domain.StatusSucceeded,
		Spec:      domain.RepositorySpec{Owner: "acme", Name: "x", Description: &desc, Topics: []string{"a", "b"}},
		StartedAt: &now, FinishedAt: &now,
		Repository: &domain.GitHubRepository{ID: 1, FullName: "acme/x"},
		Warnings:   []string{"W"},
		Error:      &domain.RequestError{Code: "C"},
	}
	c := orig.Clone()
	t.Run("値が同じ", func(t *testing.T) {
		if c.ID != "r1" || *c.Spec.Description != "説明" || c.Repository.ID != 1 || !slices.Equal(c.Spec.Topics, orig.Spec.Topics) ||
			!c.StartedAt.Equal(now) || c.Error.Code != "C" || c.Warnings[0] != "W" {
			t.Fatalf("値が違う: %+v", c)
		}
	})
	t.Run("スライスとポインタの先を書き換えても、元に影響しない", func(t *testing.T) {
		c.Spec.Topics[0] = "changed"
		*c.Spec.Description = "changed"
		*c.StartedAt = now.Add(time.Hour)
		*c.FinishedAt = now.Add(time.Hour)
		c.Repository.ID = 99
		c.Warnings[0] = "changed"
		c.Error.Code = "changed"
		if orig.Spec.Topics[0] != "a" || desc != "説明" || !orig.StartedAt.Equal(now) || !orig.FinishedAt.Equal(now) ||
			orig.Repository.ID != 1 || orig.Warnings[0] != "W" || orig.Error.Code != "C" {
			t.Fatalf("元が書き換わった: %+v", orig)
		}
	})
	t.Run("nil のスライス・ポインタは nil のまま", func(t *testing.T) {
		c := domain.RepositoryRequest{ID: "r2"}.Clone()
		if c.Spec.Topics != nil || c.Spec.Description != nil || c.StartedAt != nil || c.Repository != nil || c.Warnings != nil || c.Error != nil {
			t.Fatalf("nil が nil でなくなった: %+v", c)
		}
	})
}
