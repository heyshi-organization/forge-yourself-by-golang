package main

import (
	json "encoding/json/v2"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// mutantSet は exercises/mutants/*.json の形。
type mutantSet struct {
	Target  string   `json:"target"`  // 変異させるファイル(モジュールの中のパス)
	Package string   `json:"package"` // テストを実行するパッケージ
	Mutants []mutant `json:"mutants"`
}

type mutant struct {
	Name    string `json:"name"`
	Hint    string `json:"hint"`
	Find    string `json:"find"`
	Replace string `json:"replace"`
}

const (
	learnerTest   = "starter/internal/retry/retry_learner_test.go"
	referenceTest = "exercises/mutants/retry_reference_test.go"
	fuzzTest      = "starter/internal/domain/names_fuzz_test.go"
)

func loadMutants() (mutantSet, error) {
	var set mutantSet
	data, err := os.ReadFile("exercises/mutants/retry.json")
	if err != nil {
		return set, err
	}
	return set, json.Unmarshal(data, &set)
}

// mutation は課題10: 学習者のテストが、完成形に仕込んだバグ(ミュータント)をいくつ検出できるかを調べる。
func (r *runner) mutation(module string) int {
	testFile := learnerTest
	if module == "reference" {
		testFile = referenceTest
	}
	killed, total, err := r.runMutants(testFile, true)
	if err != nil {
		fmt.Println("❌", err)
		return 1
	}
	fmt.Printf("\nミューテーション検査: %d / %d 個のバグを検出\n", killed, total)

	fuzzOK := true
	if module == "starter" {
		fuzzOK = r.runFuzz()
	}
	if killed == total && fuzzOK {
		fmt.Println("\n✅ 課題10 に合格しました")
		return 0
	}
	return 1
}

// mutationSelfTest は、模範のテストがすべてのミュータントを検出できることを確かめる(CI 用)。
func (r *runner) mutationSelfTest() int {
	killed, total, err := r.runMutants(referenceTest, false)
	if err != nil || killed != total {
		fmt.Printf("❌ 課題10: 模範のテストが検出できないミュータントがあります(%d/%d) %v\n", killed, total, err)
		return 1
	}
	fmt.Printf("✅ 課題10(ミュータント %d 個をすべて検出)\n", total)
	return 0
}

func (r *runner) runMutants(testFile string, verbose bool) (killed, total int, err error) {
	set, err := loadMutants()
	if err != nil {
		return 0, 0, err
	}
	if _, err := os.Stat(testFile); err != nil {
		return 0, 0, fmt.Errorf("%s がありません", testFile)
	}
	targetPath := filepath.Join("reference", set.Target)
	original, err := os.ReadFile(targetPath)
	if err != nil {
		return 0, 0, err
	}
	base, err := r.mutationOverlay(set, testFile)
	if err != nil {
		return 0, 0, err
	}

	// まず、正しい実装(reference)でテストが通ることを確かめる
	if ok, out := r.goTestOverlay(base, set.Package); !ok {
		fmt.Println(out)
		return 0, 0, fmt.Errorf("あなたのテストが、正しい実装で失敗しています。テストの期待値を見直してください")
	}
	if verbose {
		fmt.Println("正しい実装(reference)で、あなたのテストが通ることを確認しました。ミュータントを1つずつ試します。")
		fmt.Println()
	}

	tmpDir, err := os.MkdirTemp("", "forge-mutants-")
	if err != nil {
		return 0, 0, err
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()
	absTarget, _ := filepath.Abs(targetPath)
	for i, m := range set.Mutants {
		if strings.Count(string(original), m.Find) != 1 {
			return killed, total, fmt.Errorf("ミュータント %s: 変異させる箇所が %s に1つだけ見つかりません(教材の不具合)", m.Name, targetPath)
		}
		mutated := filepath.Join(tmpDir, fmt.Sprintf("m%02d.go", i))
		if err := os.WriteFile(mutated, []byte(strings.Replace(string(original), m.Find, m.Replace, 1)), 0o644); err != nil {
			return killed, total, err
		}
		o := overlay{Replace: map[string]string{absTarget: mutated}}
		for k, v := range base.Replace {
			o.Replace[k] = v
		}
		total++
		ok, _ := r.goTestOverlay(o, set.Package)
		if !ok {
			killed++
			if verbose {
				fmt.Printf("  ✅ 検出: %s\n", m.Name)
			}
			continue
		}
		if verbose {
			fmt.Printf("  ❌ 見逃し: %s\n     ヒント: %s\n", m.Name, m.Hint)
		}
	}
	return killed, total, nil
}

// mutationOverlay は、reference のパッケージの既存のテストを隠し、testFile を代わりに置く overlay を作る。
func (r *runner) mutationOverlay(set mutantSet, testFile string) (overlay, error) {
	o := overlay{Replace: map[string]string{}}
	existing, _ := filepath.Glob(filepath.Join("reference", set.Package, "*_test.go"))
	for _, f := range existing {
		abs, _ := filepath.Abs(f)
		o.Replace[abs] = "" // 空文字は「このファイルは無い」という意味
	}
	src, err := filepath.Abs(testFile)
	if err != nil {
		return o, err
	}
	dst, _ := filepath.Abs(filepath.Join("reference", set.Package, "zz_learner_test.go"))
	o.Replace[dst] = src
	return o, nil
}

func (r *runner) goTestOverlay(o overlay, pkg string) (bool, string) {
	path, cleanup, err := writeOverlay(o)
	if err != nil {
		return false, err.Error()
	}
	defer cleanup()
	args := []string{"test", "-C", "reference", "-overlay", path, "-count=1", "-timeout", "60s"}
	if r.race {
		args = append(args, "-race")
	}
	out, err := exec.Command("go", append(args, "./"+pkg)...).CombinedOutput()
	return err == nil, string(out)
}

// runFuzz は、学習者が書いた Fuzz テストを短時間実行する。
func (r *runner) runFuzz() bool {
	fmt.Println()
	src, err := os.ReadFile(fuzzTest)
	if err != nil || !strings.Contains(string(src), "func FuzzValidRepositoryName(") {
		fmt.Printf("❌ %s に FuzzValidRepositoryName がありません(docs/exercises/10-testing.md)\n", fuzzTest)
		return false
	}
	fmt.Println("Fuzz テスト(FuzzValidRepositoryName)を 5秒 実行します...")
	cmd := exec.Command("go", "test", "-C", "starter", "-run", "^$", "-fuzz", "^FuzzValidRepositoryName$", "-fuzztime", "5s", "./internal/domain")
	if code := run(cmd); code != 0 {
		fmt.Println("❌ Fuzz テストが失敗しました。testdata/fuzz/ に失敗した入力が保存されています")
		return false
	}
	fmt.Println("✅ Fuzz テストが通りました")
	return true
}
