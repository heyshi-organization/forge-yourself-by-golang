// Command exercise は課題の受け入れテストを実行する。
//
//	go run ./scripts/exercise              # すべての課題の進捗を一覧する
//	go run ./scripts/exercise 03           # 課題03の受け入れテストを詳しく実行する
//	go run ./scripts/exercise 03 -reference  # 完成形(reference)で実行する(テストが正しいことの確認)
//	go run ./scripts/exercise -verify      # すべての課題が完成形で通ることを確かめる(CI 用)
//
// 受け入れテストは exercises/exNN/ にあり、1行目の「//forge:target <パッケージのディレクトリ>」で、
// どのパッケージのテストとして実行するかを決める。テストファイルは starter(または reference)に
// コピーせず、go test の -overlay で「そこにあるもの」として扱う。
package main

import (
	"bufio"
	"bytes"
	json "encoding/json/v2"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

type chapter struct {
	id    string
	title string
	kind  string // "test"(受け入れテスト), "mutation"(課題10), "lab"(課題14), "ci"(課題15), "final"(課題16)
}

var chapters = []chapter{
	{"01", "Go の基本と型", "test"},
	{"02", "スライス・マップ・ジェネリクス", "test"},
	{"03", "インターフェース", "test"},
	{"04", "エラー処理", "test"},
	{"05", "goroutine と channel", "test"},
	{"06", "context とタイムアウト・リトライ", "test"},
	{"07", "入力値検証と設定", "test"},
	{"08", "HTTP API", "test"},
	{"09", "パッケージ設計と DI", "test"},
	{"10", "テストとベンチマーク", "mutation"},
	{"11", "外部API連携とエラー分類・ログ", "test"},
	{"12", "データベース", "test"},
	{"13", "冪等性と障害からの復旧", "test"},
	{"14", "セキュリティ", "lab"},
	{"15", "CI/CD とリリース", "ci"},
	{"16", "最終課題", "final"},
}

var targetRe = regexp.MustCompile(`^//forge:target (\S+)`)

func main() {
	useReference := flag.Bool("reference", false, "starter ではなく reference(完成形)で実行する")
	verify := flag.Bool("verify", false, "すべての課題の受け入れテストが reference で通ることを確かめる(CI 用)")
	noRace := flag.Bool("norace", false, "データ競合の検出(-race)を使わない(cgo が使えない環境向け)")
	checkOrder := flag.Bool("check-order", false, "課題 N が「課題 N-1 までを実装した starter」で通ることを確かめる(教材の検査用)")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "使い方: go run ./scripts/exercise [課題番号] [-reference] [-verify] [-norace]")
	}
	// 「03 -reference」のように、フラグを課題番号の後ろに書けるようにする
	var positional []string
	args := os.Args[1:]
	for len(args) > 0 {
		if err := flag.CommandLine.Parse(args); err != nil {
			os.Exit(2)
		}
		args = flag.Args()
		if len(args) > 0 {
			positional = append(positional, args[0])
			args = args[1:]
		}
	}
	r := &runner{race: !*noRace && raceAvailable()}

	switch {
	case *checkOrder:
		os.Exit(r.checkOrder())
	case *verify:
		os.Exit(r.verifyAll())
	case len(positional) == 0:
		r.summary()
	default:
		module := "starter"
		if *useReference {
			module = "reference"
		}
		os.Exit(r.detail(strings.TrimPrefix(positional[0], "ex"), module))
	}
}

type runner struct {
	race bool
}

func raceAvailable() bool {
	out, err := exec.Command("go", "env", "CGO_ENABLED").Output()
	return err == nil && strings.TrimSpace(string(out)) == "1"
}

func find(id string) (chapter, bool) {
	if len(id) == 1 {
		id = "0" + id
	}
	for _, c := range chapters {
		if c.id == id {
			return c, true
		}
	}
	return chapter{}, false
}

// summary はすべての課題の進捗を表示する。
func (r *runner) summary() {
	fmt.Println("課題の進捗(starter/)。詳しく見るには: go run ./scripts/exercise <番号>")
	fmt.Println()
	for _, c := range chapters {
		var status string
		switch c.kind {
		case "test":
			ok, notImpl, err := r.runTests(c, "starter", false)
			switch {
			case err != nil:
				status = "⚠️  実行できません: " + err.Error()
			case ok:
				status = "✅ 合格"
			case notImpl:
				status = "⬜ 未着手(未実装の箇所があります)"
			default:
				status = "❌ 不合格"
			}
		case "mutation":
			status = "🧪 go run ./scripts/exercise 10 で確認(ミューテーション検査)"
		case "lab":
			status = "🛡️  go run ./scripts/lab status で確認"
		case "ci":
			if err := checkWorkflow("starter/ci/ci.yml", io.Discard); err == nil {
				status = "✅ 合格"
			} else {
				status = "❌ 不合格(go run ./scripts/exercise 15 で詳細)"
			}
		case "final":
			status = "📝 docs/exercises/16-final-project.md のチェックリスト"
		}
		fmt.Printf("  %s %-32s %s\n", c.id, c.title, status)
	}
}

// detail は1つの課題を詳しく実行する。
func (r *runner) detail(id, module string) int {
	c, ok := find(id)
	if !ok {
		fmt.Fprintf(os.Stderr, "課題 %q はありません(01〜16)\n", id)
		return 2
	}
	fmt.Printf("課題%s %s(%s で実行)\n\n", c.id, c.title, module)
	switch c.kind {
	case "test":
		passed, notImpl, err := r.runTests(c, module, true)
		if err != nil {
			fmt.Fprintln(os.Stderr, "実行できません:", err)
			return 1
		}
		fmt.Println()
		switch {
		case passed:
			fmt.Printf("✅ 課題%s の受け入れテストにすべて合格しました\n", c.id)
			return 0
		case notImpl:
			fmt.Printf("⬜ 未実装の箇所があります(panic: 未実装です)。上の出力で、どの関数かを確認してください\n")
		default:
			fmt.Printf("❌ 不合格のテストがあります。上の --- FAIL の行が「満たしていない受け入れ条件」です\n")
		}
		return 1
	case "mutation":
		return r.mutation(module)
	case "lab":
		fmt.Println("セキュリティ演習は go run ./scripts/lab status で確認します(docs/exercises/14-security.md)")
		return run(exec.Command("go", "run", "./scripts/lab", "status"))
	case "ci":
		path := "starter/ci/ci.yml"
		if module == "reference" {
			path = ".github/workflows/ci.yml"
		}
		if err := checkWorkflow(path, os.Stdout); err != nil {
			fmt.Println("\n❌", err)
			return 1
		}
		fmt.Println("\n✅ ワークフローの検査に合格しました。PR を作って、実際に動くことも確かめてください")
		return 0
	default:
		fmt.Println("最終課題は docs/exercises/16-final-project.md のチェックリストで確認します")
		return 0
	}
}

// verifyAll は、すべての受け入れテストとミューテーション検査が reference で通ることを確かめる。
func (r *runner) verifyAll() int {
	failed := 0
	for _, c := range chapters {
		switch c.kind {
		case "test":
			ok, _, err := r.runTests(c, "reference", false)
			if err != nil || !ok {
				fmt.Printf("❌ 課題%s: 完成形で受け入れテストが通りません(go run ./scripts/exercise %s -reference で詳細) %v\n", c.id, c.id, err)
				failed++
				continue
			}
			fmt.Printf("✅ 課題%s\n", c.id)
		case "mutation":
			if code := r.mutationSelfTest(); code != 0 {
				failed++
			}
		}
	}
	if failed > 0 {
		return 1
	}
	return 0
}

// checkOrder は、課題を番号順に進めたときに、各課題がそれより前の課題だけに依存していることを確かめる。
// 課題 N のテストを、「課題 N までは完成形・それ以降は未実装」の starter で実行する。
func (r *runner) checkOrder() int {
	tmp, err := os.MkdirTemp("", "forge-order-")
	if err != nil {
		fmt.Println(err)
		return 1
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	failed := 0
	prev := "starter" // 1つ前の課題までを実装した starter
	for _, c := range chapters {
		if c.kind != "test" {
			continue
		}
		// 実装する前は、課題のテストが失敗すること(テストが空振りしていないこと)
		if ok, _, err := r.runTests(c, prev, false); err != nil || ok {
			fmt.Printf("❌ 課題%s: 実装する前の starter でテストが通ってしまう(テストが何も確かめていない?) %v\n", c.id, err)
			failed++
		}
		dir := filepath.Join(tmp, "ex"+c.id)
		prev = dir
		gen := exec.Command("go", "run", "./scripts/genstarter", "-upto", strings.TrimLeft(c.id, "0"), "-out", dir)
		if out, err := gen.CombinedOutput(); err != nil {
			fmt.Printf("❌ 課題%s: starter を生成できません: %v\n%s", c.id, err, out)
			failed++
			continue
		}
		ok, notImpl, err := r.runTests(c, dir, false)
		switch {
		case err != nil:
			fmt.Printf("❌ 課題%s: %v\n", c.id, err)
			failed++
		case !ok:
			fmt.Printf("❌ 課題%s: 課題%sまでを実装した状態で通りません(後の課題に依存している?)未実装の箇所に到達=%v\n", c.id, c.id, notImpl)
			failed++
		default:
			fmt.Printf("✅ 課題%s(課題%sまでの実装だけで通る)\n", c.id, c.id)
		}
	}
	if failed > 0 {
		return 1
	}
	return 0
}

// testFiles は課題のテストファイルを、対象パッケージごとに返す。
func testFiles(c chapter) (map[string][]string, error) {
	files, err := filepath.Glob(filepath.Join("exercises", "ex"+c.id, "*_test.go"))
	if err != nil || len(files) == 0 {
		return nil, fmt.Errorf("exercises/ex%s にテストがありません", c.id)
	}
	byTarget := map[string][]string{}
	for _, f := range files {
		head, err := firstLine(f)
		if err != nil {
			return nil, err
		}
		m := targetRe.FindStringSubmatch(head)
		if m == nil {
			return nil, fmt.Errorf("%s の1行目に //forge:target がありません", f)
		}
		byTarget[m[1]] = append(byTarget[m[1]], f)
	}
	return byTarget, nil
}

func firstLine(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	s := bufio.NewScanner(f)
	s.Scan()
	return s.Text(), s.Err()
}

// overlay は go test -overlay に渡す JSON を作る。
type overlay struct {
	Replace map[string]string
}

func writeOverlay(o overlay) (string, func(), error) {
	f, err := os.CreateTemp("", "forge-overlay-*.json")
	if err != nil {
		return "", nil, err
	}
	data, err := json.Marshal(o)
	if err == nil {
		_, err = f.Write(data)
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return f.Name(), func() { _ = os.Remove(f.Name()) }, err
}

// runTests は課題の受け入れテストを module(starter / reference)で実行する。
func (r *runner) runTests(c chapter, module string, verbose bool) (passed, notImplemented bool, err error) {
	byTarget, err := testFiles(c)
	if err != nil {
		return false, false, err
	}
	// macOS の一時ディレクトリ(/var → /private/var)のようなシンボリックリンクを解決しておく。
	// go コマンドが使う実際のパスと、overlay のパスが食い違うと、overlay が黙って無視される
	if abs, err := filepath.Abs(module); err == nil {
		if real, err := filepath.EvalSymlinks(abs); err == nil {
			module = real
		}
	}
	o := overlay{Replace: map[string]string{}}
	var pkgs []string
	for target, files := range byTarget {
		pkgs = append(pkgs, "./"+target)
		// 対象パッケージにもともとあるテスト(reference 自身のテストや、学習者が書いたテスト)は隠す。
		// 受け入れテストと名前がぶつからないようにするため
		own, _ := filepath.Glob(filepath.Join(module, target, "*_test.go"))
		for _, f := range own {
			if abs, err := filepath.Abs(f); err == nil {
				o.Replace[abs] = ""
			}
		}
		for _, f := range files {
			src, err := filepath.Abs(f)
			if err != nil {
				return false, false, err
			}
			dst, err := filepath.Abs(filepath.Join(module, target, "zz_ex"+c.id+"_"+filepath.Base(f)))
			if err != nil {
				return false, false, err
			}
			o.Replace[dst] = src
		}
	}
	slices.Sort(pkgs)
	path, cleanup, err := writeOverlay(o)
	if err != nil {
		return false, false, err
	}
	defer cleanup()

	args := []string{"test", "-C", module, "-overlay", path, "-count=1", "-run", "^TestEx" + c.id}
	if r.race {
		args = append(args, "-race")
	}
	if verbose {
		args = append(args, "-v")
	}
	args = append(args, pkgs...)
	var out bytes.Buffer
	cmd := exec.Command("go", args...)
	cmd.Stdout, cmd.Stderr = &out, &out
	if verbose {
		cmd.Stdout, cmd.Stderr = io.MultiWriter(&out, os.Stdout), io.MultiWriter(&out, os.Stderr)
	}
	runErr := cmd.Run()
	if _, ok := errors.AsType[*exec.ExitError](runErr); runErr != nil && !ok {
		return false, false, runErr
	}
	if strings.Contains(out.String(), "[no test files]") || strings.Contains(out.String(), "no tests to run") {
		return false, false, errors.New("受け入れテストが実行されませんでした(overlay が効いていない)")
	}
	return runErr == nil, strings.Contains(out.String(), "未実装です"), nil
}

func run(cmd *exec.Cmd) int {
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		if e, ok := errors.AsType[*exec.ExitError](err); ok {
			return e.ExitCode()
		}
		return 1
	}
	return 0
}
