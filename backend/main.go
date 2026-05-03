package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"

	"github.com/google/uuid"

	"github.com/futig/guestbook/internal/config"
	"github.com/futig/guestbook/internal/handler"
	"github.com/futig/guestbook/internal/repository"
)

func main() {
	initDB := flag.Bool("init-db", false, "initialize database schema and exit")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	ctx := context.Background()

	repo, err := repository.New(ctx, cfg.YDBEndpoint, cfg.YDBDatabase)
	if err != nil {
		log.Fatalf("repository: %v", err)
	}

	if *initDB {
		if err := repo.InitSchema(ctx); err != nil {
			log.Fatalf("init schema: %v", err)
		}
		fmt.Println("schema initialized successfully")
		return
	}

	replicaID := uuid.New().String()[:8]
	h := handler.New(repo, cfg.AppVersion, replicaID)

	log.Printf("starting server on :%s (version=%s)", cfg.Port, cfg.AppVersion)
	if err := http.ListenAndServe(":"+cfg.Port, h.Router()); err != nil {
		log.Fatalf("server: %v", err)
	}
}
