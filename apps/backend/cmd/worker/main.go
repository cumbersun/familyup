package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/cumbersun/familyup/apps/backend/internal/family"
	"github.com/cumbersun/familyup/apps/backend/internal/llm"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
)

func openDatabase(databaseURL string) (*sql.DB, error) {
	config, err := pgx.ParseConfig(databaseURL)
	if err != nil {
		return nil, err
	}
	config.ConnectTimeout = 5 * time.Second
	return stdlib.OpenDB(*config), nil
}

func process(ctx context.Context, queue family.Queue, workerID string, provider llm.Provider) (bool, error) {
	claim, err := queue.Claim(ctx, workerID)
	if err != nil || claim.ID == "" {
		return false, err
	}
	handleCtx, cancel := context.WithTimeout(ctx, queue.LeaseDuration)
	defer cancel()
	switch claim.Type {
	case "extract_message", "extract_diary":
		err = family.ExtractEvents(handleCtx, queue.DB, claim)
	case "analyze_diary":
		err = family.AnalyzeDiary(handleCtx, queue.DB, claim, provider)
	case "organize_cognition":
		err = family.OrganizeCognition(handleCtx, queue.DB, claim)
	case "cleanup_deletion":
		err = family.ProcessDeletionCleanup(handleCtx, queue.DB, claim)
	default:
		_, err = queue.DiscardStale(ctx, claim, "unsupported_job")
		return true, err
	}
	switch {
	case err == nil, errors.Is(err, family.ErrStaleLease):
		return true, nil
	case ctx.Err() != nil:
		return true, ctx.Err()
	case errors.Is(err, family.ErrStaleSource), errors.Is(err, family.ErrFamilyInactive):
		_, err = queue.DiscardStale(ctx, claim, "stale_source")
	default:
		_, err = queue.Fail(ctx, claim, "handler_error")
	}
	return true, err
}

func main() {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Printf("warning: failed to load .env: %v", err)
	}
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
		var llmProvider llm.Provider
		if llmCfg, err := llm.ConfigFromEnv(); err != nil {
			log.Printf("LLM configuration error: %v", err)
		} else if p, err := llm.New(llmCfg); err == nil {
			llmProvider = p
		} else if !errors.Is(err, llm.ErrNotConfigured) {
			log.Printf("LLM provider disabled: %v", err)
		}
		var nextSchedule time.Time
		for ctx.Err() == nil {
			now := time.Now()
			if !now.Before(nextSchedule) {
				scheduleCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
				err := family.ScheduleCognition(scheduleCtx, db, now)
				cancel()
				nextSchedule = now.Add(time.Minute)
				if err != nil && ctx.Err() == nil {
					log.Print("cognition scheduling failed")
				}
			}
			worked, err := process(ctx, queue, "familyup-worker", llmProvider)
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
	if *databaseURL == "" {
		log.Println("Worker idle: DATABASE_URL is not configured")
	}
	<-ctx.Done()
	log.Println("Worker stopped")
}
