package domain_test

import (
	"strings"
	"testing"

	"example.com/rps/internal/domain"
)

// FuzzValidRepositoryName は課題10の模範解答の例。
func FuzzValidRepositoryName(f *testing.F) {
	for _, seed := range []string{"hello", "a", ".", "..", "x.git", "X.GIT", strings.Repeat("a", 100), strings.Repeat("a", 101), "日本語", "a b", ""} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, name string) {
		ok := domain.ValidRepositoryName(name)
		if !ok {
			return
		}
		if len(name) < 1 || len(name) > 100 {
			t.Fatalf("長さが範囲外なのに true: %q", name)
		}
		if strings.HasSuffix(strings.ToLower(name), ".git") || name == "." || name == ".." {
			t.Fatalf("禁止された名前なのに true: %q", name)
		}
		for _, r := range name {
			if !strings.ContainsRune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789._-", r) {
				t.Fatalf("使えない文字 %q を含むのに true: %q", r, name)
			}
		}
	})
}
