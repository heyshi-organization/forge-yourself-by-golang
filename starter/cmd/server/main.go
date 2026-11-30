// Command server は Repository Provisioning Service を起動する。
//
//	GITHUB_CLIENT=fake DB_PATH=:memory: go run ./cmd/server
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"example.com/rps/internal/app"
)

func main() {
	// Ctrl-C(SIGINT)か SIGTERM を受けたら ctx が終わり、graceful shutdown が始まる
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := app.Run(ctx, os.LookupEnv, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
