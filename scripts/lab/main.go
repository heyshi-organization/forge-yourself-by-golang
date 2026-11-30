// Command lab はセキュリティ演習(課題14)を扱う。
//
//	go run ./scripts/lab status        # 演習の一覧と、lab-workspace/ にある演習の状態
//	go run ./scripts/lab start 01      # exercise/sec-01-... ブランチを作り、脆弱なコードを lab-workspace/ に展開する
//	go run ./scripts/lab test 01       # lab-workspace/ の演習のテストを実行する(-race 付き)
//	go run ./scripts/lab verify        # 全演習で「脆弱版はテストが失敗し、修正版は通る」ことを確かめる(CI 用)
//
// 脆弱なコードは security-labs/ に .txt で保管し、main では実行・ビルド・解析の対象にしない。
// lab-workspace/ は exercise/* ブランチでだけ使う(main にマージしない。CI の Exercise Guard が失敗する)。
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

const (
	labsDir      = "security-labs"
	workspaceDir = "lab-workspace"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	var err error
	switch os.Args[1] {
	case "status", "list":
		err = status()
	case "start":
		err = start(arg(2))
	case "test":
		err = test(arg(2))
	case "verify":
		err = verify()
	default:
		usage()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "lab:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "使い方: go run ./scripts/lab status | start <番号> | test <番号> | verify")
	os.Exit(2)
}

func arg(i int) string {
	if len(os.Args) <= i {
		usage()
	}
	return os.Args[i]
}

// labs は演習のディレクトリ名("01-sql-injection" など)の一覧。
func labs() ([]string, error) {
	entries, err := os.ReadDir(labsDir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() && len(e.Name()) > 3 && e.Name()[2] == '-' {
			out = append(out, e.Name())
		}
	}
	slices.Sort(out)
	return out, nil
}

func find(id string) (string, error) {
	all, err := labs()
	if err != nil {
		return "", err
	}
	if len(id) == 1 {
		id = "0" + id
	}
	for _, l := range all {
		if strings.HasPrefix(l, id+"-") || l == id {
			return l, nil
		}
	}
	return "", fmt.Errorf("演習 %q はありません", id)
}

func status() error {
	all, err := labs()
	if err != nil {
		return err
	}
	fmt.Println("セキュリティ演習(docs/exercises/14-security.md・security-labs/README.md)")
	fmt.Println()
	for _, l := range all {
		state := "未展開(go run ./scripts/lab start " + l[:2] + ")"
		if _, err := os.Stat(filepath.Join(workspaceDir, l, "app.go")); err == nil {
			if runTests(filepath.Join(workspaceDir, l), false) == nil {
				state = "✅ テストに合格(修正済み)"
			} else {
				state = "❌ テストが失敗(脆弱なまま。go run ./scripts/lab test " + l[:2] + ")"
			}
		}
		fmt.Printf("  %s  %s\n", l, state)
	}
	return nil
}

func start(id string) error {
	lab, err := find(id)
	if err != nil {
		return err
	}
	branch := "exercise/sec-" + lab
	if out, err := exec.Command("git", "switch", "-c", branch).CombinedOutput(); err != nil {
		return fmt.Errorf("ブランチ %s を作れませんでした(既にあるなら git switch %s):\n%s", branch, branch, out)
	}
	dst := filepath.Join(workspaceDir, lab)
	if err := install(lab, dst, "vulnerable"); err != nil {
		return err
	}
	fmt.Printf(`演習 %s を %s/ に展開しました(ブランチ %s)。

  1. security-labs/%s/README.md を読む
  2. go run ./scripts/lab test %s     → テストが失敗する(= 脆弱)ことを確かめる
  3. %s/app.go を修正して、テストを全部通す(security_test.go は変更しない)
  4. コミットしてドラフト PR を作り、CodeQL が何を検出するかを見る
     ⚠️ exercise/* ブランチは main にマージしない
`, lab, dst, branch, lab, lab[:2], dst)
	return nil
}

// install は、演習のコード(vulnerable か solution)とテストを dst に置き、lab-workspace/go.mod を用意する。
func install(lab, dst, variant string) error {
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	root := filepath.Dir(dst)
	for _, f := range []string{"go.mod", "go.sum"} {
		data, err := os.ReadFile(filepath.Join(labsDir, f))
		if err != nil {
			return err
		}
		if f == "go.mod" {
			data = []byte(strings.Replace(string(data), "module example.com/labs", "module example.com/labworkspace", 1))
		}
		if err := os.WriteFile(filepath.Join(root, f), data, 0o644); err != nil {
			return err
		}
	}
	copies := map[string]string{
		filepath.Join(labsDir, lab, variant, "app.go.txt"):  filepath.Join(dst, "app.go"),
		filepath.Join(labsDir, lab, "security_test.go.txt"): filepath.Join(dst, "security_test.go"),
	}
	for src, to := range copies {
		data, err := os.ReadFile(src)
		if err != nil {
			return err
		}
		if err := os.WriteFile(to, data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func test(id string) error {
	lab, err := find(id)
	if err != nil {
		return err
	}
	dir := filepath.Join(workspaceDir, lab)
	if _, err := os.Stat(dir); err != nil {
		return fmt.Errorf("%s がありません。先に go run ./scripts/lab start %s", dir, lab[:2])
	}
	return runTests(dir, true)
}

func runTests(dir string, verbose bool) error {
	cmd := exec.Command("go", "test", "-count=1", "-race", "-v", "./"+filepath.Base(dir))
	cmd.Dir = filepath.Dir(dir)
	if verbose {
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	}
	return cmd.Run()
}

// verify は、すべての演習で「脆弱版はテストが失敗し、修正版は通る」ことを確かめる。
func verify() error {
	all, err := labs()
	if err != nil {
		return err
	}
	tmp, err := os.MkdirTemp("", "forge-labs-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	var failed []string
	for _, l := range all {
		vuln := filepath.Join(tmp, "v", l)
		sol := filepath.Join(tmp, "s", l)
		if err := errors.Join(install(l, vuln, "vulnerable"), install(l, sol, "solution")); err != nil {
			return err
		}
		// ビルドの失敗で「失敗した」ことにならないよう、先にコンパイルできることを確かめる
		for _, dir := range []string{vuln, sol} {
			vet := exec.Command("go", "vet", "./"+filepath.Base(dir))
			vet.Dir = filepath.Dir(dir)
			if out, err := vet.CombinedOutput(); err != nil {
				return fmt.Errorf("%s がコンパイルできません:\n%s", dir, out)
			}
		}
		vulnFails := runTests(vuln, false) != nil
		solPasses := runTests(sol, false) == nil
		if vulnFails && solPasses {
			fmt.Printf("✅ %s(脆弱版は失敗・修正版は合格)\n", l)
			continue
		}
		fmt.Printf("❌ %s: 脆弱版が失敗=%v 修正版が合格=%v\n", l, vulnFails, solPasses)
		failed = append(failed, l)
	}
	if len(failed) > 0 {
		return fmt.Errorf("演習の健全性の検査に失敗: %v", failed)
	}
	return nil
}
