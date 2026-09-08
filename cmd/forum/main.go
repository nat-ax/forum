package main

import (
	"forum/internal/config"
	"forum/internal/database"
	"log"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg.DBPath)
	if err != nil {
		log.Fatal("Error: failed to connect to database: ", err)
	}
	defer db.Close()
}
