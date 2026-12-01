//forge:target internal/input

package input_test

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	"example.com/rps/internal/apperr"
	"example.com/rps/internal/domain"
	"example.com/rps/internal/input"
	"example.com/rps/internal/store"
)

const valid = `{"owner":"acme","ownerType":"organization","name":"hello","visibility":"private"}`

// issuesOf は err が VALIDATION_ERROR であることを確かめ、"path: message" の一覧を返す。
func issuesOf(t *testing.T, err error) []string {
	t.Helper()
	var e *apperr.Error
	if !errors.As(err, &e) || e.Code != apperr.CodeValidation {
		t.Fatalf("VALIDATION_ERROR の *apperr.Error でない: %#v", err)
	}
	var out []string
	for _, i := range e.Issues {
		out = append(out, i.Path)
	}
	return out
}

func TestEx07_DecodeCreateRequest_Valid(t *testing.T) {
	t.Run("必須項目だけ: 既定値は description=nil, autoInit=false, topics=[]", func(t *testing.T) {
		spec, err := input.DecodeCreateRequest(strings.NewReader(valid))
		if err != nil {
			t.Fatal(err)
		}
		want := domain.RepositorySpec{Owner: "acme", OwnerType: domain.OwnerOrganization, Name: "hello", Visibility: domain.VisibilityPrivate, Topics: []string{}}
		if fmt.Sprintf("%#v", spec) != fmt.Sprintf("%#v", want) {
			t.Fatalf("got %#v", spec)
		}
	})
	t.Run("すべての項目", func(t *testing.T) {
		spec, err := input.DecodeCreateRequest(strings.NewReader(
			`{"owner":"me","ownerType":"user","name":"x.y","visibility":"public","description":"説明","autoInit":true,"topics":["go","api"]}`))
		if err != nil {
			t.Fatal(err)
		}
		if spec.OwnerType != domain.OwnerUser || spec.Description == nil || *spec.Description != "説明" || !spec.AutoInit ||
			!slices.Equal(spec.Topics, []string{"go", "api"}) || spec.Visibility != domain.VisibilityPublic {
			t.Fatalf("got %+v", spec)
		}
	})
	t.Run("description の空文字は「空の説明」として受け付ける(省略とは区別する)", func(t *testing.T) {
		spec, err := input.DecodeCreateRequest(strings.NewReader(strings.Replace(valid, `}`, `,"description":""}`, 1)))
		if err != nil || spec.Description == nil || *spec.Description != "" {
			t.Fatalf("got %+v %v", spec, err)
		}
	})
	t.Run("description と topics の null は省略と同じ", func(t *testing.T) {
		spec, err := input.DecodeCreateRequest(strings.NewReader(strings.Replace(valid, `}`, `,"description":null,"topics":null}`, 1)))
		if err != nil || spec.Description != nil || spec.Topics == nil || len(spec.Topics) != 0 {
			t.Fatalf("got %#v %v", spec, err)
		}
	})
}

func TestEx07_DecodeCreateRequest_Invalid(t *testing.T) {
	cases := []struct {
		name string
		body string
		want []string // 問題のある項目のパス
	}{
		{"必須項目がすべて無い: 全部の問題を返す", `{}`, []string{"owner", "ownerType", "name", "visibility"}},
		{"null は無いのと同じ", `null`, []string{"owner", "ownerType", "name", "visibility"}},
		{"owner の形が不正", strings.Replace(valid, `"acme"`, `"-acme"`, 1), []string{"owner"}},
		{"ownerType が未知", strings.Replace(valid, `"organization"`, `"org"`, 1), []string{"ownerType"}},
		{"name が .git で終わる", strings.Replace(valid, `"hello"`, `"x.git"`, 1), []string{"name"}},
		{"visibility が未知", strings.Replace(valid, `"private"`, `"internal"`, 1), []string{"visibility"}},
		{"description が 351文字", strings.Replace(valid, `}`, `,"description":"`+strings.Repeat("あ", 351)+`"}`, 1), []string{"description"}},
		{"topics の要素が不正(位置を示す)", strings.Replace(valid, `}`, `,"topics":["ok","NG"]}`, 1), []string{"topics.1"}},
		{"topics が重複", strings.Replace(valid, `}`, `,"topics":["a","a"]}`, 1), []string{"topics"}},
		{"topics が 21個", strings.Replace(valid, `}`, `,"topics":[`+strings.TrimSuffix(strings.Repeat(`"t",`, 21), ",")+`]}`, 1), []string{"topics", "topics"}},
		{"未知の項目(大文字・小文字も区別する)", strings.Replace(valid, `}`, `,"Name":"x"}`, 1), []string{"Name"}},
		{"未知の項目(Mass Assignment を防ぐ)", strings.Replace(valid, `}`, `,"isAdmin":true}`, 1), []string{"isAdmin"}},
		{"同じ項目が重複", `{"owner":"acme","owner":"evil","ownerType":"user","name":"x","visibility":"public"}`, []string{"owner"}},
		{"型が違う(位置を示す)", strings.Replace(valid, `}`, `,"topics":[1]}`, 1), []string{"topics.0"}},
		{"型が違う(autoInit が文字列)", strings.Replace(valid, `}`, `,"autoInit":"true"}`, 1), []string{"autoInit"}},
		{"JSON の後ろに余分なデータ", valid + ` {}`, []string{"(body)"}},
		{"JSON として壊れている", `{"owner":`, []string{"(body)"}},
		{"空のボディ", ``, []string{"(body)"}},
		{"オブジェクトでない", `[1,2]`, []string{"(body)"}},
		{"不正な UTF-8", "{\"owner\":\"\xff\",\"ownerType\":\"user\",\"name\":\"x\",\"visibility\":\"public\"}", []string{"(body)"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := input.DecodeCreateRequest(strings.NewReader(c.body))
			got := issuesOf(t, err)
			slices.Sort(got)
			slices.Sort(c.want)
			// 不正な UTF-8 は (body) でもその項目のパスでもよい
			if c.want[0] == "(body)" && len(got) == 1 && strings.Contains(c.name, "UTF-8") {
				return
			}
			if !slices.Equal(got, c.want) {
				t.Fatalf("問題の項目: got %v, want %v", got, c.want)
			}
		})
	}
	t.Run("エラーメッセージに入力値そのものを含めない", func(t *testing.T) {
		secretish := "ghp_ThisLooksLikeASecretValue1234567890"
		_, err := input.DecodeCreateRequest(strings.NewReader(strings.Replace(valid, `"hello"`, `"`+secretish+`.git"`, 1)))
		var e *apperr.Error
		if !errors.As(err, &e) {
			t.Fatal(err)
		}
		for _, i := range e.Issues {
			if strings.Contains(i.Message, secretish) || strings.Contains(i.Path, secretish) {
				t.Fatalf("入力値が含まれている: %+v", i)
			}
		}
	})
	t.Run("ボディが http.MaxBytesReader の上限を超えたら PAYLOAD_TOO_LARGE", func(t *testing.T) {
		big := strings.Replace(valid, `}`, `,"description":"`+strings.Repeat("a", 2000)+`"}`, 1)
		body := http.MaxBytesReader(httptest.NewRecorder(), noCloser{strings.NewReader(big)}, 100)
		_, err := input.DecodeCreateRequest(body)
		if apperr.CodeOf(err) != apperr.CodePayloadTooLarge {
			t.Fatalf("got %v", err)
		}
	})
}

type noCloser struct{ *strings.Reader }

func (noCloser) Close() error { return nil }

func TestEx07_IdempotencyKeyAndCorrelationID(t *testing.T) {
	if err := input.ValidateIdempotencyKey("abc-DEF_12345678"); err != nil {
		t.Errorf("正しいキーでエラー: %v", err)
	}
	if apperr.CodeOf(input.ValidateIdempotencyKey("")) != apperr.CodeIdempotencyKeyRequired {
		t.Error("空なら IDEMPOTENCY_KEY_REQUIRED")
	}
	for _, k := range []string{"short", strings.Repeat("a", 129), "has space-123", "日本語のキー12345", "a.b.c.d.e.f"} {
		if apperr.CodeOf(input.ValidateIdempotencyKey(k)) != apperr.CodeIdempotencyKeyInvalid {
			t.Errorf("%q は IDEMPOTENCY_KEY_INVALID", k)
		}
	}
	if err := input.ValidateIdempotencyKey(strings.Repeat("a", 128)); err != nil {
		t.Error("128文字は可")
	}
	for id, want := range map[string]bool{"abc.DEF_123-4": true, "1234567": false, strings.Repeat("a", 64): true, strings.Repeat("a", 65): false, "abc\r\nInjected: 1": false, "abc 1234": false} {
		if got := input.ValidCorrelationID(id); got != want {
			t.Errorf("ValidCorrelationID(%q) = %v", id, got)
		}
	}
}

func TestEx07_ParseListQuery(t *testing.T) {
	parse := func(q string) (store.ListFilter, error) {
		v, err := url.ParseQuery(q)
		if err != nil {
			t.Fatal(err)
		}
		return input.ParseListQuery(v)
	}
	t.Run("既定値は limit=20, offset=0, 全状態", func(t *testing.T) {
		f, err := parse("")
		if err != nil || f != (store.ListFilter{Limit: 20}) {
			t.Fatalf("got %+v %v", f, err)
		}
	})
	t.Run("指定した値", func(t *testing.T) {
		f, err := parse("limit=5&offset=10&status=FAILED")
		if err != nil || f != (store.ListFilter{Limit: 5, Offset: 10, Status: domain.StatusFailed}) {
			t.Fatalf("got %+v %v", f, err)
		}
	})
	cases := map[string][]string{
		"limit=0":                   {"limit"},
		"limit=101":                 {"limit"},
		"limit=abc":                 {"limit"},
		"offset=-1":                 {"offset"},
		"offset=1000001":            {"offset"},
		"status=done":               {"status"},
		"foo=1":                     {"foo"},
		"limit=1&limit=2":           {"limit"},
		"limit=0&offset=-1&zzz=1&a": {"a", "limit", "offset", "zzz"},
	}
	for q, want := range cases {
		t.Run("不正: "+q, func(t *testing.T) {
			_, err := parse(q)
			got := issuesOf(t, err)
			slices.Sort(got)
			if !slices.Equal(got, want) {
				t.Fatalf("問題の項目: got %v, want %v", got, want)
			}
		})
	}
}
