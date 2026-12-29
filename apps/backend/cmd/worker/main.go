package main

import (
	"context"
	"database/sql"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/cumbersun/familyup/apps/backend/internal/family"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
)

func openDatabase(databaseURL string) (*sql.DB, error) {
	config, err := pgx.ParseConfig(databaseURL)
	if err != nil {
		return nil, err
	}
	config.ConnectTimeout = 5 * time.Second
	return stdlib.OpenDB(*config), nil
}

type handler func(context.Context, family.Claim) error

func process(ctx context.Context, queue family.Queue, workerID string, handle handler) (bool, error) {
	claim, err := queue.Claim(ctx, workerID)
	if err != nil || claim.ID == "" {
		return false, err
	}
	handleCtx, cancel := context.WithTimeout(ctx, queue.LeaseDuration)
	defer cancel()
	if err := handle(handleCtx, claim); err != nil {
		if ctx.Err() != nil {
			return true, ctx.Err()
		}
		_, retryErr := queue.Fail(ctx, claim, "handler_error")
		return true, retryErr
	}
	_, err = queue.Complete(ctx, claim)
	return true, err
}

func main() {
	databaseURL := flag.String("database-url", os.Getenv("DATABASE_URL"), "PostgreSQL connection string")
	lease := flag.Duration("lease", 30*time.Second, "job lease duration")
	poll := flag.Duration("poll", 250*time.Millisecond, "idle poll interval")
	flag.Parse()
	if *lease <= 0 || *poll <= 0 {
		log.Fatal("lease and poll durations must be positive")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	log.Println("Worker started")
	if *databaseURL != "" {
		db, err := openDatabase(*databaseURL)
		if err != nil {
			log.Fatal("invalid DATABASE_URL")
		}
		defer db.Close()
		queue := family.Queue{DB: db, LeaseDuration: *lease}
		for ctx.Err() == nil {
			worked, err := process(ctx, queue, "familyup-worker", func(context.Context, family.Claim) error { return nil })
			if err != nil && ctx.Err() == nil {
				log.Print("worker operation failed")
			}
			if !worked || err != nil {
				select {
				case <-ctx.Done():
				case <-time.After(*poll):
				}
			}
		}
	}
	<-ctx.Done()
	log.Println("Worker stopped")
}
