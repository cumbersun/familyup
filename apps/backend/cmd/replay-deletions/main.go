package main

import (
	"context"
	"encoding/json"
	"flag"
	"log"
	"os"
	"time"

	"github.com/cumbersun/familyup/apps/backend/internal/family"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
)

func main() {
	databaseURL := flag.String("database-url", os.Getenv("DATABASE_URL"), "PostgreSQL connection string")
	exportPath := flag.String("export", "", "Optional path to export sanitized deletion_ledger JSON")
	importPath := flag.String("import", "", "Optional path to import deletion_ledger JSON before replaying")
	flag.Parse()

	if *databaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}
	config, err := pgx.ParseConfig(*databaseURL)
	if err != nil {
		log.Fatal("invalid DATABASE_URL")
	}
	config.ConnectTimeout = 5 * time.Second
	db := stdlib.OpenDB(*config)
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if *exportPath != "" {
		entries, err := family.ExportDeletionLedger(ctx, db)
		if err != nil {
			log.Fatalf("export failed: %v", err)
		}
		data, err := json.MarshalIndent(entries, "", "  ")
		if err != nil {
			log.Fatalf("marshal failed: %v", err)
		}
		if err := os.WriteFile(*exportPath, data, 0o600); err != nil {
			log.Fatalf("write export failed: %v", err)
		}
		log.Printf("exported_entries=%d", len(entries))
		return
	}

	var replayed int
	if *importPath != "" {
		raw, err := os.ReadFile(*importPath)
		if err != nil {
			log.Fatalf("read import failed: %v", err)
		}
		var snapshot []family.LedgerSnapshotEntry
		if err := json.Unmarshal(raw, &snapshot); err != nil {
			log.Fatalf("invalid ledger snapshot json: %v", err)
		}
		replayed, err = family.ImportAndReplayDeletionLedger(ctx, db, snapshot)
		if err != nil {
			log.Fatalf("import and replay failed: %v", err)
		}
	} else {
		replayed, err = family.ReplayDeletionLedger(ctx, db)
		if err != nil {
			log.Fatalf("replay failed: %v", err)
		}
	}
	log.Printf("replayed_entries=%d", replayed)
}
