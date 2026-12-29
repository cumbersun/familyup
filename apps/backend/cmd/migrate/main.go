package main

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
)

//go:embed migrations/*.sql
var migrations embed.FS

func main() {
	log.SetFlags(0)
	if len(os.Args) != 2 {
		log.Fatal("usage: migrate up|down|status")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()

	if err := run(ctx, os.Args[1], os.Getenv("DATABASE_URL"), os.Stdout); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, action, databaseURL string, output io.Writer) error {
	switch action {
	case "up", "down", "status":
	default:
		return errors.New("usage: migrate up|down|status")
	}
	if databaseURL == "" {
		return errors.New("DATABASE_URL is required")
	}
	config, err := pgx.ParseConfig(databaseURL)
	if err != nil {
		return errors.New("invalid DATABASE_URL")
	}
	config.ConnectTimeout = 5 * time.Second
	db := stdlib.OpenDB(*config)
	defer db.Close()
	if err := db.PingContext(ctx); err != nil {
		return errors.New("could not connect to PostgreSQL")
	}

	files, err := fs.Sub(migrations, "migrations")
	if err != nil {
		return errors.New("could not open embedded migrations")
	}
	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return errors.New("could not initialize migration locker")
	}
	provider, err := goose.NewProvider(goose.DialectPostgres, db, files,
		goose.WithSessionLocker(locker),
		goose.WithTableName("public.goose_db_version"),
		goose.WithSlog(slog.New(slog.NewTextHandler(io.Discard, nil))),
	)
	if err != nil {
		return errors.New("could not initialize migration provider")
	}

	switch action {
	case "up":
		_, err = provider.Up(ctx)
	case "down":
		_, err = provider.Down(ctx)
		if errors.Is(err, goose.ErrNoNextVersion) {
			return errors.New("no migration to roll back")
		}
	}
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			return fmt.Errorf("migration %s failed (SQLSTATE %s)", action, pgErr.SQLState())
		}
		return fmt.Errorf("migration %s failed", action)
	}
	version, err := provider.GetDBVersion(ctx)
	if err != nil {
		return errors.New("could not read migration version")
	}
	_, err = fmt.Fprintf(output, "schema version: %d\n", version)
	return err
}
