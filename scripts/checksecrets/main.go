// Command checksecrets は、Git で管理しているファイルに、秘密情報や個人情報らしいものが含まれていないかを調べる。
// GitHub の Secret Scanning(Push Protection)の前の、手元と CI での簡易な検査。
//
//	go run ./scripts/checksecrets
package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
)

var patterns = []struct {
	name string
	re   *regexp.Regexp
}{
	{"GitHub のトークン", regexp.MustCompile(`\b(gh[pousr]_[A-Za-z0-9]{36,}|github_pat_[A-Za-z0-9_]{60,})\b`)},
	{"AWS のアクセスキー", regexp.MustCompile(`\b(AKIA|ASIA)[A-Z0-9]{16}\b`)},
	{"秘密鍵", regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----`)},
	{"メールアドレス", regexp.MustCompile(`\b[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}\b`)},
}

// allowedEmail は、載せてよいメールアドレス(例示用のドメイン・URL の認証情報の例・GitHub の noreply)。
var allowedEmail = regexp.MustCompile(`@(example\.(com|org|net)|[a-z.-]*\.example|github\.com|users\.noreply\.github\.com|anthropic\.com)$`)

func main() {
	out, err := exec.Command("git", "ls-files", "-z").Output()
	if err != nil {
		fmt.Fprintln(os.Stderr, "git ls-files に失敗:", err)
		os.Exit(2)
	}
	found := 0
	for _, path := range strings.Split(strings.TrimRight(string(out), "\x00"), "\x00") {
		if path == "" || strings.HasSuffix(path, "go.sum") || path == "scripts/checksecrets/main.go" {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil || bytes.IndexByte(data, 0) >= 0 { // 読めない・バイナリは飛ばす
			continue
		}
		s := bufio.NewScanner(bytes.NewReader(data))
		s.Buffer(make([]byte, 1024*1024), 1024*1024)
		for line := 1; s.Scan(); line++ {
			for _, p := range patterns {
				for _, m := range p.re.FindAllString(s.Text(), -1) {
					if p.name == "メールアドレス" && allowedEmail.MatchString(m) {
						continue
					}
					fmt.Printf("%s:%d: %s らしい文字列があります\n", path, line, p.name)
					found++
				}
			}
		}
	}
	if found > 0 {
		fmt.Printf("\n%d 件見つかりました。本物なら削除し、秘密情報ならすぐに無効化・ローテーションしてください\n", found)
		os.Exit(1)
	}
	fmt.Println("秘密情報・個人情報らしい文字列は見つかりませんでした")
}
