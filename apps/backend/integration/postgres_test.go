package integration

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
)

func TestMigratedPostgresFixture(t *testing.T) {
	databaseURL := os.Getenv("FAMILYUP_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("run npm run check:local to initialize a PostgreSQL test fixture")
	}

	config, err := pgx.ParseConfig(databaseURL)
	if err != nil {
		t.Fatal("invalid PostgreSQL fixture configuration")
	}
	db := stdlib.OpenDB(*config)
	t.Cleanup(func() { _ = db.Close() })

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var schemaExists bool
	var initialMigrationCount int
	err = db.QueryRowContext(ctx, `
		SELECT EXISTS (SELECT FROM pg_namespace WHERE nspname = 'familyup'),
		       (SELECT count(*) FROM public.goose_db_version WHERE version_id = 1 AND is_applied)
	`).Scan(&schemaExists, &initialMigrationCount)
	if err != nil {
		t.Fatal("could not read schema and migration state from the PostgreSQL fixture")
	}
	if !schemaExists || initialMigrationCount != 1 {
		t.Fatalf("unexpected fixture state: familyup schema present=%t, applied initial migrations=%d",
			schemaExists, initialMigrationCount)
	}
}
