package server

import (
	"database/sql"
	"log"
	"net/http"
	"time"

	"forum/internal/config"
	"forum/internal/repository"
	"forum/internal/service"
	"forum/internal/handlers"
)

func Run(cfg *config.Config, db *sql.DB) error {

	postRepo := repository.NewPostRepository(db)

	postService := service.NewPostService(postRepo)

	h := handlers.NewHandler(postService)

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           Router(h),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	log.Printf("Server running on http://localhost:%s", cfg.Port)

	return server.ListenAndServe()
}
