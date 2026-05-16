package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	pgxdriver "github.com/wb-go/wbf/dbpg/pgx-driver"
	"github.com/wb-go/wbf/logger"

	"github.com/ponchik327/SalesTracker/internal/config"
	"github.com/ponchik327/SalesTracker/internal/handler"
	"github.com/ponchik327/SalesTracker/internal/httpserver"
	"github.com/ponchik327/SalesTracker/internal/repository"
	"github.com/ponchik327/SalesTracker/internal/service"
)

func main() {
	if err := run(); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "fatal: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	configPath := flag.String("config", "config.yaml", "path to config file")
	envPath := flag.String("env", ".env", "path to env file (optional)")
	flag.Parse()

	cfg, err := config.Load(*configPath, *envPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	log, err := logger.InitLogger(logger.ZapEngine, cfg.App.Name, cfg.App.Env,
		logger.WithLevel(parseLogLevel(cfg.Logger.Level)),
	)
	if err != nil {
		return fmt.Errorf("init logger: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := runMigrations(cfg, log); err != nil {
		return fmt.Errorf("migrations: %w", err)
	}

	pg, err := pgxdriver.New(cfg.Postgres.DSN(), log,
		pgxdriver.MaxPoolSize(cfg.Postgres.MaxPoolSize),
		pgxdriver.MaxConnAttempts(cfg.Postgres.MaxConnAttempts),
		pgxdriver.BaseRetryDelay(cfg.Postgres.BaseRetryDelay),
		pgxdriver.MaxRetryDelay(cfg.Postgres.MaxRetryDelay),
	)
	if err != nil {
		return fmt.Errorf("connect postgres: %w", err)
	}
	defer pg.Close()

	repo := repository.NewItemRepository(pg)
	itemSvc := service.NewItemService(repo)
	analyticsSvc := service.NewAnalyticsService(repo)
	h := handler.New(itemSvc, analyticsSvc)
	srv := httpserver.New(cfg.HTTP, h, log)

	if err := srv.Run(ctx); err != nil {
		return fmt.Errorf("http server: %w", err)
	}
	log.Info("shutdown complete")
	return nil
}

func runMigrations(cfg *config.Config, log logger.Logger) error {
	m, err := migrate.New(cfg.Migrations.Path, cfg.Postgres.DSN())
	if err != nil {
		return fmt.Errorf("init migrate: %w", err)
	}
	defer func() {
		if srcErr, dbErr := m.Close(); srcErr != nil || dbErr != nil {
			log.Warn("migrate close", "src_err", srcErr, "db_err", dbErr)
		}
	}()
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("migrate up: %w", err)
	}
	log.Info("migrations applied")
	return nil
}

func parseLogLevel(s string) logger.Level {
	switch s {
	case "debug":
		return logger.DebugLevel
	case "warn":
		return logger.WarnLevel
	case "error":
		return logger.ErrorLevel
	default:
		return logger.InfoLevel
	}
}
