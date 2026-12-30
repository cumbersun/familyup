package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/cumbersun/familyup/apps/backend/internal/auth"
	"github.com/cumbersun/familyup/apps/backend/internal/family"
	"github.com/cumbersun/familyup/apps/backend/internal/llm"
	"github.com/cumbersun/familyup/apps/backend/internal/stt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"

	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Printf("warning: failed to load .env: %v", err)
	}
	host := flag.String("host", "127.0.0.1", "HTTP bind address")
	port := flag.Int("port", 8080, "HTTP port")
	flag.Parse()

	server, err := rest.NewServer(rest.RestConf{Host: *host, Port: *port, Timeout: 55000, MaxBytes: 7 * 1024 * 1024, Middlewares: rest.MiddlewaresConf{Timeout: true, MaxBytes: true}})
	if err != nil {
		log.Fatal(err)
	}
	defer server.Stop()

	server.AddRoute(rest.Route{
		Method: http.MethodGet,
		Path:   "/healthz",
		Handler: func(w http.ResponseWriter, r *http.Request) {
			httpx.OkJsonCtx(r.Context(), w, map[string]string{"status": "ok"})
		},
	})
	var db *sql.DB
	if databaseURL := os.Getenv("DATABASE_URL"); databaseURL != "" {
		config, err := pgx.ParseConfig(databaseURL)
		if err != nil {
			log.Fatal("invalid DATABASE_URL")
		}
		config.ConnectTimeout = 5 * time.Second
		db = stdlib.OpenDB(*config)
		defer db.Close()
		sessions := auth.New(db)
		server.AddRoutes(sessions.Routes())
		server.AddRoutes(family.Routes(db, sessions))
		var llmProvider llm.Provider
		if llmCfg, err := llm.ConfigFromEnv(); err != nil {
			log.Printf("LLM configuration error: %v", err)
		} else if p, err := llm.New(llmCfg); err == nil {
			llmProvider = p
		} else if !errors.Is(err, llm.ErrNotConfigured) {
			log.Printf("LLM provider disabled: %v", err)
		}
		server.AddRoutes(family.SafetyRoutes(db, sessions, llmProvider))
		server.AddRoutes(family.AdvisorRoutes(db, sessions, llmProvider))
		var sttProvider stt.Provider
		if sttCfg, err := stt.ConfigFromEnv(); err != nil {
			log.Printf("STT configuration error: %v", err)
		} else if p, err := stt.New(sttCfg); err == nil {
			sttProvider = p
		} else if !errors.Is(err, stt.ErrNotConfigured) {
			log.Printf("STT provider disabled: %v", err)
		}
		server.AddRoutes(family.SpeechRoutes(db, sessions, sttProvider))
	}
	server.AddRoute(rest.Route{
		Method: http.MethodGet,
		Path:   "/readyz",
		Handler: func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
			defer cancel()
			if db == nil || db.PingContext(ctx) != nil {
				httpx.WriteJsonCtx(ctx, w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
				return
			}
			httpx.OkJsonCtx(ctx, w, map[string]string{"status": "ok"})
		},
	})
	log.Printf("API listening on %s:%d", *host, *port)
	server.Start()
}
