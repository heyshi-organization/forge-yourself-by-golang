package main

import (
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
)

var (
	usesRe      = regexp.MustCompile(`^\s*-?\s*uses:\s*([^\s#]+)`)
	pinnedRe    = regexp.MustCompile(`@[0-9a-f]{40}$`)
	topPermsRe  = regexp.MustCompile(`(?m)^permissions:`)
	writeAllRe  = regexp.MustCompile(`(?m)^\s*permissions:\s*write-all`)
	injectionRe = regexp.MustCompile(`\$\{\{\s*github\.(event|head_ref)`)
	runLineRe   = regexp.MustCompile(`^\s*-?\s*run:`)
	triggerRe   = regexp.MustCompile(`(?m)^\s*pull_request_target:`)
	checkoutRe  = regexp.MustCompile(`actions/checkout@`)
	timeoutRe   = regexp.MustCompile(`(?m)^\s+timeout-minutes:`)
	persistRe   = regexp.MustCompile(`(?m)^\s+persist-credentials:\s*false`)
	setupGoRe   = regexp.MustCompile(`actions/setup-go@`)
	goVersionRe = regexp.MustCompile(`go-version-file:`)
)

// requiredSteps は、品質ゲートとして必ず実行してほしいコマンド。
var requiredSteps = []struct {
	name string
	re   *regexp.Regexp
}{
	{"フォーマット検査(gofmt -l)", regexp.MustCompile(`gofmt -l`)},
	{"静的検査(go vet)", regexp.MustCompile(`go vet`)},
	{"Lint(golangci-lint)", regexp.MustCompile(`golangci-lint`)},
	{"テスト(go test -race)", regexp.MustCompile(`go test[^\n]*-race`)},
	{"go.mod の整合性(go mod tidy の差分 または go mod verify)", regexp.MustCompile(`go mod (tidy|verify)`)},
	{"脆弱性検査(govulncheck)", regexp.MustCompile(`govulncheck`)},
}

// checkWorkflow は GitHub Actions のワークフローを、文字列のパターンで検査する(課題15)。
// YAML を完全には解釈しないので、ここで合格しても、実際に PR で動かして確かめること。
func checkWorkflow(path string, w io.Writer) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	// コメント行は検査しない(「TODO: gofmt -l を足す」のようなコメントで合格しないように)
	var kept []string
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "#") {
			line = ""
		}
		kept = append(kept, line)
	}
	text := strings.Join(kept, "\n")
	var problems []string
	add := func(format string, args ...any) { problems = append(problems, fmt.Sprintf(format, args...)) }

	if !topPermsRe.MatchString(text) {
		add("トップレベルに permissions がありません(最小権限。例: permissions: {} や contents: read)")
	}
	if writeAllRe.MatchString(text) {
		add("permissions: write-all は使わないでください")
	}
	if triggerRe.MatchString(text) {
		add("pull_request_target は使わないでください(fork の PR のコードを、秘密情報のある権限で動かしてしまう)")
	}
	inRun := false
	for i, line := range strings.Split(text, "\n") {
		if m := usesRe.FindStringSubmatch(line); m != nil && !strings.HasPrefix(m[1], "./") && !pinnedRe.MatchString(m[1]) {
			add("%d行目: %s を 40桁のコミット SHA で固定してください(例: actions/checkout@<SHA> # v5.0.0)", i+1, m[1])
		}
		if runLineRe.MatchString(line) {
			inRun = true
		} else if strings.Contains(line, ":") && !strings.HasPrefix(strings.TrimSpace(line), "#") && !strings.HasPrefix(line, "          ") {
			inRun = false
		}
		if inRun && injectionRe.MatchString(line) {
			add("%d行目: run の中に ${{ github.event... }} を直接書かないでください(スクリプトインジェクション)。env 経由で渡す", i+1)
		}
	}
	if checkoutRe.MatchString(text) && !persistRe.MatchString(text) {
		add("actions/checkout に persist-credentials: false を付けてください(後のステップにトークンを残さない)")
	}
	if !timeoutRe.MatchString(text) {
		add("job に timeout-minutes を付けてください(止まらないジョブで時間を使い切らない)")
	}
	if !setupGoRe.MatchString(text) || !goVersionRe.MatchString(text) {
		add("actions/setup-go を go-version-file: go.mod(など)で使ってください(Go のバージョンを1か所で管理する)")
	}
	for _, s := range requiredSteps {
		if !s.re.MatchString(text) {
			add("品質ゲートのステップがありません: %s", s.name)
		}
	}

	_, _ = fmt.Fprintf(w, "検査: %s\n", path)
	if len(problems) == 0 {
		_, _ = fmt.Fprintln(w, "  問題は見つかりませんでした")
		return nil
	}
	for _, p := range problems {
		_, _ = fmt.Fprintln(w, "  - "+p)
	}
	return fmt.Errorf("%d 件の問題があります", len(problems))
}
