package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/cumbersun/familyup/apps/backend/internal/auth"
	"github.com/cumbersun/familyup/apps/backend/internal/family"
	"github.com/cumbersun/familyup/apps/backend/internal/stt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"

	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func main() {
	host := flag.String("host", "127.0.0.1", "HTTP bind address")
	port := flag.Int("port", 8080, "HTTP port")
	flag.Parse()

	server, err := rest.NewServer(rest.RestConf{Host: *host, Port: *port})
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
	if databaseURL := os.Getenv("DATABASE_URL"); databaseURL != "" {
		config, err := pgx.ParseConfig(databaseURL)
		if err != nil {
			log.Fatal("invalid DATABASE_URL")
		}
		config.ConnectTimeout = 5 * time.Second
		db := stdlib.OpenDB(*config)
		defer db.Close()
		sessions := auth.New(db)
		server.AddRoutes(sessions.Routes())
		server.AddRoutes(family.Routes(db, sessions))
		provider := family.PrototypeProvider(strings.ToLower(strings.TrimSpace(os.Getenv("FAMILYUP_LLM_PROVIDER"))))
		server.AddRoutes(family.SafetyRoutes(db, sessions, provider))
		server.AddRoutes(family.AdvisorRoutes(db, sessions, provider))
		var sttProvider stt.Provider
		if sttCfg, err := stt.ConfigFromEnv(); err == nil {
			sttProvider, _ = stt.New(sttCfg)
		}
		server.AddRoutes(family.SpeechRoutes(db, sessions, sttProvider))
	}
	log.Printf("API listening on %s:%d", *host, *port)
	server.Start()
}
