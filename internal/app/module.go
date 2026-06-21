// Package app is the composition root. It declares the fx module that wires every
// layer together and manages the database and HTTP server lifecycles.
package app

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"

	"github.com/pyshx/deployments-service/internal/application"
	"github.com/pyshx/deployments-service/internal/domain/deployment"
	"github.com/pyshx/deployments-service/internal/infrastructure/auth"
	"github.com/pyshx/deployments-service/internal/infrastructure/config"
	"github.com/pyshx/deployments-service/internal/infrastructure/sqlite"
	"github.com/pyshx/deployments-service/internal/interfaces/httpapi"
)

// Module is the full dependency graph for the service.
var Module = fx.Options(
	fx.Provide(
		config.Load,
		provideLogger,
		provideDB,
		provideRepository,
		provideTokenService,
		application.NewDeploymentService,
		httpapi.NewHandler,
		httpapi.NewRouter,
		provideHTTPServer,
	),
	// Order matters: initDB appends its OnStart hook before registerServer does,
	// so the schema is migrated and seeded before the server accepts traffic.
	fx.Invoke(initDB),
	fx.Invoke(registerServer),
	fx.WithLogger(func(logger *slog.Logger) fxevent.Logger {
		return &fxevent.SlogLogger{Logger: logger}
	}),
)

// provideLogger builds the application logger at the configured level.
func provideLogger(cfg config.Config) *slog.Logger {
	handler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: parseLevel(cfg.LogLevel)})
	return slog.New(handler)
}

func parseLevel(level string) slog.Level {
	switch strings.ToLower(level) {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// provideDB opens the connection pool and closes it when the app stops.
func provideDB(lc fx.Lifecycle, cfg config.Config) (*sql.DB, error) {
	pool, err := sqlite.Open(cfg.DBPath)
	if err != nil {
		return nil, err
	}
	lc.Append(fx.Hook{
		OnStop: func(context.Context) error { return pool.Close() },
	})
	return pool, nil
}

// provideRepository hands the application layer the SQLite implementation behind
// the domain's Repository interface.
func provideRepository(pool *sql.DB) deployment.Repository {
	return sqlite.NewRepository(pool)
}

func provideTokenService(cfg config.Config) *auth.TokenService {
	return auth.NewTokenService(cfg.JWTSecret)
}

func provideHTTPServer(cfg config.Config, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}
}

// initDB runs migrations and seeding at startup, before the server is serving.
func initDB(lc fx.Lifecycle, pool *sql.DB, logger *slog.Logger) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			if err := sqlite.Migrate(ctx, pool); err != nil {
				return err
			}
			logger.Info("database migrations applied")

			inserted, err := sqlite.Seed(ctx, pool)
			if err != nil {
				return err
			}
			if inserted > 0 {
				logger.Info("seeded sample deployments", "count", inserted)
			}
			return nil
		},
	})
}

// registerServer starts the HTTP server on app start and shuts it down cleanly on
// stop. Binding happens synchronously so a port-in-use error fails startup loudly
// instead of disappearing into a goroutine.
func registerServer(lc fx.Lifecycle, srv *http.Server, logger *slog.Logger) {
	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			listener, err := net.Listen("tcp", srv.Addr)
			if err != nil {
				return err
			}
			logger.Info("http server listening", "addr", srv.Addr)
			go func() {
				if err := srv.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
					logger.Error("http server stopped unexpectedly", "error", err)
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			return srv.Shutdown(ctx)
		},
	})
}
