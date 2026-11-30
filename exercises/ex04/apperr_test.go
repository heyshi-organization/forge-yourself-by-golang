//forge:target internal/apperr

package apperr_test

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"testing"

	"example.com/rps/internal/apperr"
)

func TestEx04_NewAndWrap(t *testing.T) {
	e := apperr.New(apperr.CodeNotFound)
	if e.Code != apperr.CodeNotFound || e.Err != nil {
		t.Fatalf("New: %+v", e)
	}
	w := apperr.Wrap(apperr.CodeInternal, io.EOF)
	if w.Code != apperr.CodeInternal || w.Err != io.EOF {
		t.Fatalf("Wrap: %+v", w)
	}
}

func TestEx04_ErrorString(t *testing.T) {
	cases := []struct {
		e    *apperr.Error
		want string
	}{
		{apperr.New(apperr.CodeNotFound), "NOT_FOUND"},
		{&apperr.Error{Code: apperr.CodeInternal, Detail: "保存に失敗"}, "INTERNAL_ERROR: 保存に失敗"},
		{apperr.Wrap(apperr.CodeInternal, io.EOF), "INTERNAL_ERROR: EOF"},
		{&apperr.Error{Code: apperr.CodeInternal, Detail: "読み込み", Err: io.EOF}, "INTERNAL_ERROR: 読み込み: EOF"},
	}
	for _, c := range cases {
		if got := c.e.Error(); got != c.want {
			t.Errorf("got %q, want %q", got, c.want)
		}
	}
}

func TestEx04_UnwrapAndIs(t *testing.T) {
	t.Run("errors.Is で原因までたどれる(Unwrap)", func(t *testing.T) {
		err := fmt.Errorf("処理中: %w", apperr.Wrap(apperr.CodeInternal, io.EOF))
		if !errors.Is(err, io.EOF) {
			t.Fatal("原因の io.EOF にたどり着けない")
		}
	})
	t.Run("errors.Is でコードを比べられる(Is メソッド)", func(t *testing.T) {
		err := fmt.Errorf("外側: %w", &apperr.Error{Code: apperr.CodeNotFound, Detail: "id=1"})
		if !errors.Is(err, apperr.New(apperr.CodeNotFound)) {
			t.Fatal("同じコードなのに Is が false")
		}
		if errors.Is(err, apperr.New(apperr.CodeInternal)) {
			t.Fatal("違うコードなのに Is が true")
		}
	})
	t.Run("errors.As で *apperr.Error を取り出せる", func(t *testing.T) {
		err := fmt.Errorf("外側: %w", &apperr.Error{Code: apperr.CodeRequestInProgress, RequestID: "r1"})
		var e *apperr.Error
		if !errors.As(err, &e) || e.RequestID != "r1" {
			t.Fatalf("取り出せない: %v", err)
		}
	})
}

func TestEx04_Catalog(t *testing.T) {
	if apperr.Status(apperr.CodeNotFound) != http.StatusNotFound || apperr.Status(apperr.CodeGitHubTimeout) != http.StatusGatewayTimeout {
		t.Error("Status が違う")
	}
	if apperr.Status("NO_SUCH_CODE") != http.StatusInternalServerError {
		t.Error("未知のコードは 500")
	}
	if apperr.Message(apperr.CodeNotFound) != "指定されたリソースが見つかりません。" {
		t.Error("Message が違う")
	}
	if apperr.Message("NO_SUCH_CODE") != apperr.Message(apperr.CodeInternal) {
		t.Error("未知のコードの Message は INTERNAL_ERROR の文面")
	}
	if !apperr.Known(apperr.CodeValidation) || apperr.Known("NO_SUCH_CODE") {
		t.Error("Known が違う")
	}
}

func TestEx04_CodeOf(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want apperr.Code
	}{
		{"nil は空", nil, ""},
		{"*apperr.Error そのもの", apperr.New(apperr.CodeNotFound), apperr.CodeNotFound},
		{"%w でラップされていても取り出せる", fmt.Errorf("a: %w", fmt.Errorf("b: %w", apperr.New(apperr.CodeOwnerMismatch))), apperr.CodeOwnerMismatch},
		{"errors.Join の中でも取り出せる", errors.Join(io.EOF, apperr.New(apperr.CodeGitHubTimeout)), apperr.CodeGitHubTimeout},
		{"想定外のエラーは INTERNAL_ERROR", io.EOF, apperr.CodeInternal},
	}
	for _, c := range cases {
		if got := apperr.CodeOf(c.err); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestEx04_Issues(t *testing.T) {
	t.Run("errors.Join や %w の中の *FieldError を、順番どおりにすべて集める", func(t *testing.T) {
		err := fmt.Errorf("入力: %w", errors.Join(
			&apperr.FieldError{Path: "owner", Message: "必須です"},
			io.EOF, // FieldError でないものは無視する
			errors.Join(&apperr.FieldError{Path: "name", Message: "不正"}, &apperr.FieldError{Path: "topics.0", Message: "不正"}),
		))
		got := apperr.Issues(err)
		want := []apperr.FieldIssue{{"owner", "必須です"}, {"name", "不正"}, {"topics.0", "不正"}}
		if fmt.Sprint(got) != fmt.Sprint(want) {
			t.Fatalf("got %v, want %v", got, want)
		}
	})
	t.Run("無ければ nil", func(t *testing.T) {
		if got := apperr.Issues(io.EOF); got != nil {
			t.Fatalf("got %#v", got)
		}
		if got := apperr.Issues(nil); got != nil {
			t.Fatalf("got %#v", got)
		}
	})
}

func TestEx04_Validation(t *testing.T) {
	t.Run("nil なら、本当に nil(nil インターフェースの罠を避ける)", func(t *testing.T) {
		if err := apperr.Validation(nil); err != nil {
			t.Fatalf("nil でない: %#v", err)
		}
	})
	t.Run("入力エラーを VALIDATION_ERROR にし、Issues と原因を持つ", func(t *testing.T) {
		cause := errors.Join(&apperr.FieldError{Path: "name", Message: "必須です"})
		err := apperr.Validation(cause)
		var e *apperr.Error
		if !errors.As(err, &e) || e.Code != apperr.CodeValidation || len(e.Issues) != 1 || e.Issues[0].Path != "name" {
			t.Fatalf("got %#v", err)
		}
		var fe *apperr.FieldError
		if !errors.As(err, &fe) {
			t.Fatal("原因の *FieldError にたどり着けない")
		}
	})
}
