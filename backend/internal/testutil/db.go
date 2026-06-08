package testutil

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"hr-app/internal/database"

	"github.com/jackc/pgx/v5/pgxpool"
)

type TestDB struct {
	Pool *pgxpool.Pool
	DSN  string
}

func SetupDB(t *testing.T) *TestDB {
	t.Helper()

	ctx := context.Background()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://hr:hr@localhost:5432/hr_test?sslmode=disable"
	}

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Skipf("postgres not available (%s): %v", dsn, err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		t.Skipf("postgres not available (%s): %v", dsn, err)
	}

	migrationsPath := migrationsDir()
	if err := database.RunMigrations(dsn, migrationsPath); err != nil {
		pool.Close()
		t.Fatalf("run migrations: %v", err)
	}

	db := &TestDB{
		Pool: pool,
		DSN:  dsn,
	}

	t.Cleanup(func() {
		pool.Close()
	})

	return db
}

func (db *TestDB) Reset(t *testing.T) {
	t.Helper()

	ctx := context.Background()
	_, err := db.Pool.Exec(ctx, `
		TRUNCATE TABLE employee_departments, employees, departments RESTART IDENTITY CASCADE
	`)
	if err != nil {
		t.Fatalf("reset database: %v", err)
	}
}

func migrationsDir() string {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		return "file://migrations"
	}
	path := filepath.Join(filepath.Dir(filename), "..", "..", "migrations")
	abs, err := filepath.Abs(path)
	if err != nil {
		return "file://migrations"
	}
	return "file://" + abs
}
