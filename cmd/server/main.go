package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/elephantatech/archive-search/internal/api"
	"github.com/elephantatech/archive-search/internal/auth"
	"github.com/elephantatech/archive-search/internal/config"
	"github.com/elephantatech/archive-search/internal/database"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	db, err := database.Open(cfg)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}

	authService := auth.NewService(db, cfg)
	router := api.NewRouter(cfg, authService)

	addr := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)
	log.Printf("Archive Search server starting on %s", addr)

	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
