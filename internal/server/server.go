package server

import (
	"database/sql"
	"log"
	"net/http"
	"time"

	"forum/internal/config"
	"forum/internal/handler"
	"forum/internal/repository"
	"forum/internal/service"
)

func Run(cfg *config.Config, db *sql.DB) error {

	repo := repository.NewRepository(db)
	postRepo := repository.NewPostRepository(db)

	svc := service.NewService(repo)
	postSvc := service.NewPostService(postRepo)
	handlers := handler.NewHandler(svc, postSvc)

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           Router(handlers),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	log.Printf("Server running on http://localhost:%s", cfg.Port)

	return server.ListenAndServe()
}
