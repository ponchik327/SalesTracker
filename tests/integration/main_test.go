//go:build integration

package integration_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	pgxdriver "github.com/wb-go/wbf/dbpg/pgx-driver"
	"github.com/wb-go/wbf/logger"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

var pgPool *pgxdriver.Postgres

func TestMain(m *testing.M) {
	code, err := runMain(m)
	if err != nil {
		fmt.Fprintf(os.Stderr, "TestMain: %v\n", err)
		os.Exit(1)
	}
	os.Exit(code)
}

func runMain(m *testing.M) (int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	c, err := postgres.Run(ctx, "postgres:16-alpine",
		postgres.WithDatabase("salestracker_test"),
		postgres.WithUsername("test"),
		postgres.WithPassword("test"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(2*time.Minute),
		),
	)
	if err != nil {
		return 0, fmt.Errorf("run postgres container: %w", err)
	}
	defer func() { _ = c.Terminate(context.Background()) }()

	dsn, err := c.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		return 0, fmt.Errorf("connection string: %w", err)
	}

	migrationsPath, err := filepath.Abs(filepath.Join("..", "..", "migrations"))
	if err != nil {
		return 0, err
	}
	mig, err := migrate.New("file://"+migrationsPath, dsn)
	if err != nil {
		return 0, fmt.Errorf("init migrate: %w", err)
	}
	if err := mig.Up(); err != nil && err.Error() != "no change" {
		return 0, fmt.Errorf("migrate up: %w", err)
	}
	srcErr, dbErr := mig.Close()
	if srcErr != nil {
		return 0, fmt.Errorf("migrate close (src): %w", srcErr)
	}
	if dbErr != nil {
		return 0, fmt.Errorf("migrate close (db): %w", dbErr)
	}

	log, err := logger.InitLogger(logger.SlogEngine, "tests", "test")
	if err != nil {
		return 0, fmt.Errorf("init logger: %w", err)
	}

	pg, err := pgxdriver.New(dsn, log, pgxdriver.MaxPoolSize(5), pgxdriver.MaxConnAttempts(5))
	if err != nil {
		return 0, fmt.Errorf("connect pgx: %w", err)
	}
	defer pg.Close()
	pgPool = pg

	return m.Run(), nil
}

func truncateItems(t *testing.T) {
	t.Helper()
	if _, err := pgPool.Pool.Exec(context.Background(), "TRUNCATE items RESTART IDENTITY"); err != nil {
		t.Fatalf("truncate: %v", err)
	}
}
