package server

import (
	"database/sql"
	"forum/internal/config"
	"forum/internal/handler"
	"forum/internal/repository"
	"forum/internal/service"
	"log"
	"net/http"
	"time"

	authPackage "github.com/markusnieminen1/basic-auth"
)

func Run(cfg *config.Config, db *sql.DB) error {
	repo := repository.NewRepository(db)

	authApp, err := authPackage.NewAuthApp(authPackage.Config{DB: db})

	if err != nil {
		return err
	}

	svc := service.NewService(repo, authApp.AccountService)

	handlers, err := handler.NewHandler(svc, authApp)
	if err != nil {
		return err
	}

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           Router(handlers, authApp),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	log.Printf("Server running on http://localhost:%s", cfg.Port)

	return server.ListenAndServe()
}
