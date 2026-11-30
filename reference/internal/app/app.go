// Package app は、アプリ全体の依存を組み立てる場所(Composition Root)。
// 具体的な実装(SQLite・go-github など)を選んで new するのは、原則としてここだけ。
package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"example.com/rps/internal/clock"
	"example.com/rps/internal/config"
	"example.com/rps/internal/github"
	"example.com/rps/internal/httpapi"
	"example.com/rps/internal/ids"
	"example.com/rps/internal/logging"
	"example.com/rps/internal/provision"
	"example.com/rps/internal/retry"
	"example.com/rps/internal/service"
	"example.com/rps/internal/store"
)

// Overrides は、テストで差し替えたい依存。nil のものは設定(Config)から決める。
type Overrides struct {
	Store  store.Store
	GitHub github.Client
	Clock  clock.Clock
	IDs    ids.Generator
}

// App は組み立てたアプリ。
type App struct {
	Handler http.Handler
	Service *service.Service
	// Close は、開いた資源(DB など)を閉じる。
	Close func() error
}

// FakeLogin は GITHUB_CLIENT=fake のときの、認証ユーザーのログイン名。
const FakeLogin = "fake-user"

// @starter-begin ex09

// Build は設定 cfg から App を組み立てる。
//   - Store: Overrides.Store、無ければ DBPath が ":memory:" なら store.NewMemory、それ以外は store.Open
//     (DB のファイルを置くディレクトリが無ければ作る)
//   - GitHub: Overrides.GitHub、無ければ GitHubClient が fake なら github.NewFake(FakeLogin, 時計)、github なら github.NewREST
//   - プロビジョナー: provision.NewResilient(タイムアウト = GitHubTimeout、
//     リトライ = 最大 GitHubMaxAttempts 回・初回の待ち 500ms・待ちの上限 10秒、時計)
//   - Service: service.New(ログ・リース = ProcessingLease・時計・ID)
//   - Handler: httpapi.NewHandler
//
// 時計と ID は Overrides にあればそれを使い、無ければ clock.System と ids.UUID。
func Build(ctx context.Context, cfg config.Config, logger *slog.Logger, o Overrides) (*App, error) {
	closeFn := func() error { return nil }
	if o.Clock == nil {
		o.Clock = clock.System{}
	}
	if o.IDs == nil {
		o.IDs = ids.UUID{}
	}
	if o.Store == nil {
		if cfg.DBPath == ":memory:" {
			o.Store = store.NewMemory()
		} else {
			if err := os.MkdirAll(filepath.Dir(cfg.DBPath), 0o700); err != nil {
				return nil, fmt.Errorf("DB のディレクトリを作れません: %w", err)
			}
			db, err := store.Open(ctx, cfg.DBPath)
			if err != nil {
				return nil, err
			}
			o.Store, closeFn = db, db.Close
		}
	}
	if o.GitHub == nil {
		switch cfg.GitHubClient {
		case config.GitHubClientFake:
			o.GitHub = github.NewFake(FakeLogin, o.Clock)
		default:
			rest, err := github.NewREST(cfg.GitHubToken)
			if err != nil {
				return nil, errors.Join(err, closeFn())
			}
			o.GitHub = rest
		}
	}
	prov := provision.NewResilient(o.GitHub,
		provision.WithTimeout(cfg.GitHubTimeout),
		provision.WithRetryPolicy(retry.Policy{MaxAttempts: cfg.GitHubMaxAttempts, BaseDelay: 500 * time.Millisecond, MaxDelay: 10 * time.Second}),
		provision.WithClock(o.Clock),
	)
	svc := service.New(o.Store, prov,
		service.WithLogger(logger),
		service.WithLease(cfg.ProcessingLease),
		service.WithClock(o.Clock),
		service.WithIDs(o.IDs),
	)
	return &App{Handler: httpapi.NewHandler(svc, logger), Service: svc, Close: closeFn}, nil
}

// @starter-else
//| // TODO(ex09): 依存を組み立てる(docs/exercises/09-packages-and-di.md)
//|
//| // Build は設定 cfg から App を組み立てる。
//| //   - Store: Overrides.Store、無ければ DBPath が ":memory:" なら store.NewMemory、それ以外は store.Open
//| //     (DB のファイルを置くディレクトリが無ければ作る)
//| //   - GitHub: Overrides.GitHub、無ければ GitHubClient が fake なら github.NewFake(FakeLogin, 時計)、github なら github.NewREST
//| //   - プロビジョナー: provision.NewResilient(タイムアウト = GitHubTimeout、
//| //     リトライ = 最大 GitHubMaxAttempts 回・初回の待ち 500ms・待ちの上限 10秒、時計)
//| //   - Service: service.New(ログ・リース = ProcessingLease・時計・ID)
//| //   - Handler: httpapi.NewHandler
//| //
//| // 時計と ID は Overrides にあればそれを使い、無ければ clock.System と ids.UUID。
//| func Build(ctx context.Context, cfg config.Config, logger *slog.Logger, o Overrides) (*App, error) {
//| 	panic(notimpl.Ex("09"))
//| }
// @starter-end

// Run は、環境変数から設定を読み、アプリを起動して、ctx が終わるまで動かす(main から呼ばれる)。
// 起動時に、中断されたまま残っている要求を復旧する。
func Run(ctx context.Context, lookup func(string) (string, bool), stdout io.Writer) error {
	cfg, err := config.Load(lookup)
	if err != nil {
		return fmt.Errorf("設定が不正です:\n%w", err)
	}
	logger := logging.New(stdout, cfg.LogLevel)
	a, err := Build(ctx, cfg, logger, Overrides{})
	if err != nil {
		return err
	}
	defer func() {
		if err := a.Close(); err != nil {
			logger.Error("終了処理に失敗", "err", err)
		}
	}()

	report, err := a.Service.RecoverStale(ctx)
	if err != nil {
		return err
	}
	if report.Checked > 0 {
		logger.Warn("中断された要求を復旧しました", "checked", report.Checked, "outcomes", report.Outcomes)
	}

	addr := net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port))
	ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp", addr)
	if err != nil {
		return err
	}
	logger.Info("起動しました", "addr", ln.Addr().String(), "githubClient", cfg.GitHubClient, "dbPath", cfg.DBPath)
	if err := httpapi.Serve(ctx, httpapi.NewServer(addr, a.Handler), ln, cfg.ShutdownTimeout); err != nil {
		return err
	}
	logger.Info("停止しました")
	return nil
}
