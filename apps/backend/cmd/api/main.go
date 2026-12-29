package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/cumbersun/familyup/apps/backend/internal/auth"
	"github.com/cumbersun/familyup/apps/backend/internal/family"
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
	}
	log.Printf("API listening on %s:%d", *host, *port)
	server.Start()
}
