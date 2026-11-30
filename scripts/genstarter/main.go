// Command genstarter は、reference/(完成形)から starter/(学習者が書く場所)を生成する。
//
// reference のファイルの中の、次の印で囲まれた部分を置き換える。
//
//	// @starter-begin ex05      ← ここから
//	(完成形のコード)
//	// @starter-else            ← ここから下の「//| 」で始まる行が、starter での中身になる
//	//| (starter のコード)
//	// @starter-end
//
// コメントの記号は // と -- と # に対応する(Go・SQL・YAML)。
// Go のファイルは、置き換えた後に「使われなくなった import」を消し、notimpl の import を足して整形する。
//
//	go run ./scripts/genstarter          # starter/ を更新する
//	go run ./scripts/genstarter -check   # starter/ が最新か確かめる(CI 用。差分があれば失敗)
//	go run ./scripts/genstarter -upto 05 -out /tmp/x  # 課題05までは完成形のまま残した starter を作る(課題の順番の検査用)
//
// starter にしか無いファイル(README や、学習者が書くテストの雛形など)には触らない。
package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

const (
	referenceDir = "reference"
	notimplPath  = "example.com/rps/internal/notimpl"
)

var (
	starterDir = "starter"
	upto       = 0 // この番号以下の課題は、完成形のコードを残す
)

var (
	markerRe = regexp.MustCompile(`^\s*(//|--|#) @starter-(begin|else|end)\b(?: ex([0-9]+))?`)
	lineRe   = regexp.MustCompile(`^(\s*)(//|--|#)\|( ?)(.*)$`)
)

func main() {
	check := flag.Bool("check", false, "starter/ が最新か確かめるだけで、書き換えない")
	flag.StringVar(&starterDir, "out", starterDir, "出力先のディレクトリ")
	flag.IntVar(&upto, "upto", 0, "この番号以下の課題は、完成形のコードを残す")
	flag.Parse()
	if err := run(*check); err != nil {
		fmt.Fprintln(os.Stderr, "genstarter:", err)
		os.Exit(1)
	}
}

func run(check bool) error {
	var stale []string
	err := filepath.WalkDir(referenceDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(referenceDir, p)
		if d.IsDir() {
			if d.Name() == "data" || d.Name() == "testdata" {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(p, "_test.go") || strings.HasPrefix(d.Name(), ".") || rel == "README.md" {
			return nil // reference 自身のテストと README は starter に入れない(starter には自分の README がある)
		}
		src, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		out, err := transform(rel, src)
		if err != nil {
			return fmt.Errorf("%s: %w", p, err)
		}
		dst := filepath.Join(starterDir, rel)
		current, _ := os.ReadFile(dst)
		if bytes.Equal(current, out) {
			return nil
		}
		if check {
			stale = append(stale, dst)
			return nil
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		if upto == 0 {
			fmt.Println("更新:", dst)
		}
		return os.WriteFile(dst, out, 0o644)
	})
	if err != nil {
		return err
	}
	if len(stale) > 0 {
		return fmt.Errorf("starter/ が reference/ と食い違っています。go run ./scripts/genstarter を実行してください:\n  %s",
			strings.Join(stale, "\n  "))
	}
	return nil
}

// transform は1つのファイルを starter 用に変換する。
func transform(rel string, src []byte) ([]byte, error) {
	out, changed, err := replaceMarkers(string(src))
	if err != nil {
		return nil, err
	}
	if !changed || !strings.HasSuffix(rel, ".go") {
		return []byte(out), nil
	}
	return fixImports(rel, []byte(out))
}

// replaceMarkers は印で囲まれた部分を、starter のコードに置き換える。
func replaceMarkers(src string) (string, bool, error) {
	lines := strings.SplitAfter(src, "\n")
	var b strings.Builder
	const (
		outside = iota
		inReference
		inStarter
	)
	state, changed, keep := outside, false, false
	for i, line := range lines {
		m := markerRe.FindStringSubmatch(line)
		kind := ""
		if m != nil {
			kind = m[2]
		}
		switch {
		case kind == "begin" && state == outside:
			n, _ := strconv.Atoi(m[3])
			state, changed, keep = inReference, true, n != 0 && n <= upto
		case state == inReference && keep && kind == "":
			b.WriteString(line) // 完成形のまま残す課題
		case state == inStarter && keep && kind == "":
			// 完成形を残すので、starter のコードは捨てる
		case kind == "else" && state == inReference:
			state = inStarter
		case kind == "end" && state == inStarter:
			state = outside
		case kind != "":
			return "", false, fmt.Errorf("%d行目: 印 @starter-%s の位置が不正です", i+1, kind)
		case state == inReference:
			// 完成形のコードは捨てる
		case state == inStarter:
			lm := lineRe.FindStringSubmatch(strings.TrimRight(line, "\n"))
			if lm == nil {
				return "", false, fmt.Errorf("%d行目: @starter-else と @starter-end の間は「//| 」で始めてください", i+1)
			}
			b.WriteString(lm[1] + lm[4] + "\n")
		default:
			b.WriteString(line)
		}
	}
	if state != outside {
		return "", false, fmt.Errorf("@starter-end がありません")
	}
	return b.String(), changed, nil
}

// fixImports は、使われていない import を消し、必要なら notimpl の import を足して整形する。
func fixImports(rel string, src []byte) ([]byte, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, rel, src, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("変換後のコードを解析できません: %w", err)
	}
	used := map[string]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok {
			if id, ok := sel.X.(*ast.Ident); ok {
				used[id.Name] = true
			}
		}
		return true
	})

	hasNotimpl := false
	for _, decl := range f.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.IMPORT {
			continue
		}
		kept := gen.Specs[:0]
		for _, spec := range gen.Specs {
			is := spec.(*ast.ImportSpec)
			p, _ := strconv.Unquote(is.Path.Value)
			if p == notimplPath {
				hasNotimpl = true
			}
			if name := importName(is, p); name == "_" || name == "." || used[name] {
				kept = append(kept, is)
			}
		}
		gen.Specs = kept
	}
	if used["notimpl"] && !hasNotimpl {
		addImport(f, notimplPath)
	}
	// 空になった import 宣言を消す
	decls := f.Decls[:0]
	for _, decl := range f.Decls {
		if gen, ok := decl.(*ast.GenDecl); ok && gen.Tok == token.IMPORT && len(gen.Specs) == 0 {
			continue
		}
		decls = append(decls, decl)
	}
	f.Decls = decls

	var buf bytes.Buffer
	if err := format.Node(&buf, fset, f); err != nil {
		return nil, err
	}
	// import を消すと空行が残るので、標準ライブラリとそれ以外の2グループに並べ直してから整形する
	return format.Source(regroupImports(buf.Bytes()))
}

// regroupImports は import ( ... ) の中の空行を消し、標準ライブラリ・それ以外の順の2グループにする。
func regroupImports(src []byte) []byte {
	s := string(src)
	start := strings.Index(s, "\nimport (\n")
	if start < 0 {
		return src
	}
	start += len("\nimport (\n")
	end := strings.Index(s[start:], "\n)\n")
	if end < 0 {
		return src
	}
	end += start
	var std, other []string
	for _, line := range strings.Split(s[start:end], "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		q := line[strings.Index(line, `"`)+1:]
		if first, _, _ := strings.Cut(q, "/"); strings.Contains(first, ".") {
			other = append(other, line)
		} else {
			std = append(std, line)
		}
	}
	groups := []string{}
	if len(std) > 0 {
		groups = append(groups, strings.Join(std, "\n"))
	}
	if len(other) > 0 {
		groups = append(groups, strings.Join(other, "\n"))
	}
	return []byte(s[:start] + strings.Join(groups, "\n\n") + s[end:])
}

func importName(is *ast.ImportSpec, p string) string {
	if is.Name != nil {
		return is.Name.Name
	}
	base := path.Base(p)
	if regexp.MustCompile(`^v[0-9]+$`).MatchString(base) { // "math/rand/v2" の名前は rand
		base = path.Base(path.Dir(p))
	}
	return base
}

func addImport(f *ast.File, p string) {
	spec := &ast.ImportSpec{Path: &ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(p)}}
	for _, decl := range f.Decls {
		if gen, ok := decl.(*ast.GenDecl); ok && gen.Tok == token.IMPORT {
			gen.Specs = append(gen.Specs, spec)
			if !gen.Lparen.IsValid() {
				gen.Lparen = gen.Pos()
				gen.Rparen = gen.End()
			}
			return
		}
	}
	f.Decls = append([]ast.Decl{&ast.GenDecl{Tok: token.IMPORT, Specs: []ast.Spec{spec}}}, f.Decls...)
}
