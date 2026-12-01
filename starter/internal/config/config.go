// Package config は、環境変数からアプリの設定を読む。
package config

import (
	"log/slog"
	"time"

	"example.com/rps/internal/notimpl"
	"example.com/rps/internal/secret"
)

// GitHub クライアントの種類。
const (
	GitHubClientGitHub = "github" // 本物の GitHub API を呼ぶ(GITHUB_TOKEN が必要)
	GitHubClientFake   = "fake"   // GitHub に接続せず、メモリ上の Fake で動く(学習・動作確認用)
)

// Config はアプリの設定。
type Config struct {
	Host            string
	Port            int
	AllowPublicBind bool
	// DBPath は SQLite のファイル。":memory:" ならインメモリの Store を使う。
	DBPath       string
	LogLevel     slog.Level
	GitHubClient string
	// GitHubToken は秘密情報。fmt や slog で表示しても中身は出ない。
	GitHubToken       secret.String
	GitHubTimeout     time.Duration
	GitHubMaxAttempts int
	ProcessingLease   time.Duration
	ShutdownTimeout   time.Duration
}

// Error は、1つの環境変数の設定ミス。Message に値そのものは含めない(秘密情報かもしれないため)。
type Error struct {
	Var     string
	Message string
}

func (e *Error) Error() string { return e.Var + ": " + e.Message }

var logLevels = map[string]slog.Level{
	"debug": slog.LevelDebug, "info": slog.LevelInfo, "warn": slog.LevelWarn, "error": slog.LevelError,
}

var loopbackHosts = map[string]bool{"127.0.0.1": true, "::1": true, "localhost": true}

// TODO(ex07): docs/exercises/07-validation-and-config.md の仕様に従って実装する。

// Load は環境変数を読んで Config を作る。lookup には os.LookupEnv を渡す(テストでは差し替える)。
//
//	変数                 既定値              制約
//	HOST                 127.0.0.1           ループバック(127.0.0.1 / ::1 / localhost)以外は ALLOW_PUBLIC_BIND=true が必要
//	PORT                 3000                0〜65535 の整数
//	ALLOW_PUBLIC_BIND    false               true / false
//	DB_PATH              ./data/app.sqlite   ":memory:" ならインメモリ
//	LOG_LEVEL            info                debug / info / warn / error
//	GITHUB_CLIENT        github              github / fake
//	GITHUB_TOKEN         (なし)              GITHUB_CLIENT=github なら必須
//	GITHUB_TIMEOUT       10s                 Go の時間の書式(time.ParseDuration)。100ms〜60s
//	GITHUB_MAX_ATTEMPTS  4                   1〜10 の整数
//	PROCESSING_LEASE     5m                  時間の書式。1s 以上
//	SHUTDOWN_TIMEOUT     10s                 時間の書式。1s〜60s
//
// 値が空文字の変数は、設定されていないものとして扱う(既定値を使う)。
// 問題が1つでもあれば、すべての問題(*Error)を errors.Join でまとめて返す。
// エラーメッセージに環境変数の値を含めてはいけない。
func Load(lookup func(string) (string, bool)) (Config, error) {
	panic(notimpl.Ex("07"))
}
