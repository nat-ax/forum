package server

import (
	"database/sql"
	"forum/internal/config"
	"log"
	"net/http"
	"time"
)

func Run(cfg *config.Config, db *sql.DB) error {
	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           Router(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	log.Printf("Server running on http://localhost:%s", cfg.Port)

	return server.ListenAndServe()
}
