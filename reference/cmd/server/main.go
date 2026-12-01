// Command server は Repository Provisioning Service を起動する。
//
//	GITHUB_CLIENT=fake DB_PATH=:memory: go run ./cmd/server
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"example.com/rps/internal/app"
)

// version はビルド時に -ldflags "-X main.version=..." で埋め込む(埋め込まなければ "dev")。
var version = "dev"

func main() {
	showVersion := flag.Bool("version", false, "バージョンを表示して終了する")
	flag.Parse()
	if *showVersion {
		fmt.Println(version)
		return
	}

	// Ctrl-C(SIGINT)か SIGTERM を受けたら ctx が終わり、graceful shutdown が始まる
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := app.Run(ctx, os.LookupEnv, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
