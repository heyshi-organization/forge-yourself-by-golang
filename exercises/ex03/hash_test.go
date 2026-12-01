//forge:target internal/domain

package domain_test

import (
	"fmt"
	"regexp"
	"testing"

	"example.com/rps/internal/domain"
)

func strPtr(s string) *string { return &s }

func baseSpec() domain.RepositorySpec {
	return domain.RepositorySpec{
		Owner: "acme", OwnerType: domain.OwnerOrganization, Name: "hello", Description: strPtr("説明"),
		Visibility: domain.VisibilityPrivate, AutoInit: true, Topics: []string{"b", "a"},
	}
}

func TestEx03_SpecString(t *testing.T) {
	s := baseSpec()
	if got := s.String(); got != "acme/hello" {
		t.Errorf("String() = %q", got)
	}
	if got := fmt.Sprint(s); got != "acme/hello" {
		t.Errorf("fmt.Sprint が String() を使っていない: %q", got)
	}
	var stringer fmt.Stringer = s // fmt.Stringer インターフェースを満たすこと
	_ = stringer
}

func TestEx03_HashSpec(t *testing.T) {
	h := domain.HashSpec(baseSpec())
	t.Run("16進数64文字", func(t *testing.T) {
		if !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(h) {
			t.Fatalf("形式が違う: %q", h)
		}
	})
	t.Run("同じ内容なら同じハッシュ。topics の順番は無視する", func(t *testing.T) {
		s := baseSpec()
		s.Topics = []string{"a", "b"}
		if domain.HashSpec(s) != h {
			t.Fatal("topics の順番でハッシュが変わる")
		}
	})
	t.Run("HashSpec は引数の topics を並べ替えない", func(t *testing.T) {
		s := baseSpec()
		domain.HashSpec(s)
		if s.Topics[0] != "b" {
			t.Fatal("引数の topics が変更された")
		}
	})
	t.Run("どのフィールドが違っても、ハッシュが変わる", func(t *testing.T) {
		mods := map[string]func(*domain.RepositorySpec){
			"Owner":           func(s *domain.RepositorySpec) { s.Owner = "acme2" },
			"OwnerType":       func(s *domain.RepositorySpec) { s.OwnerType = domain.OwnerUser },
			"Name":            func(s *domain.RepositorySpec) { s.Name = "hello2" },
			"Description":     func(s *domain.RepositorySpec) { s.Description = strPtr("別") },
			"Visibility":      func(s *domain.RepositorySpec) { s.Visibility = domain.VisibilityPublic },
			"AutoInit":        func(s *domain.RepositorySpec) { s.AutoInit = false },
			"Topics":          func(s *domain.RepositorySpec) { s.Topics = []string{"a"} },
			"Description=nil": func(s *domain.RepositorySpec) { s.Description = nil },
		}
		for name, mod := range mods {
			s := baseSpec()
			mod(&s)
			if domain.HashSpec(s) == h {
				t.Errorf("%s を変えてもハッシュが同じ", name)
			}
		}
	})
	t.Run("Description の nil と空文字は区別する", func(t *testing.T) {
		a, b := baseSpec(), baseSpec()
		a.Description, b.Description = nil, strPtr("")
		if domain.HashSpec(a) == domain.HashSpec(b) {
			t.Fatal("nil と \"\" が同じハッシュ")
		}
	})
	t.Run("フィールドの区切りがあいまいにならない(owner=ab,name=c と owner=a,name=bc は違う)", func(t *testing.T) {
		a, b := baseSpec(), baseSpec()
		a.Owner, a.Name = "ab", "c"
		b.Owner, b.Name = "a", "bc"
		if domain.HashSpec(a) == domain.HashSpec(b) {
			t.Fatal("区切りがあいまい")
		}
		c, d := baseSpec(), baseSpec()
		c.Topics, d.Topics = []string{"ab"}, []string{"a", "b"}
		if domain.HashSpec(c) == domain.HashSpec(d) {
			t.Fatal("topics の区切りがあいまい")
		}
	})
}
