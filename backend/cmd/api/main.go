package main

import (
	"fmt"
	"log"

	"feedsystem_new/internal/account"
	"feedsystem_new/internal/config"
	"feedsystem_new/internal/db"
	"feedsystem_new/internal/router"
)

func main() {
	cfg := config.Load()

	database, err := db.New(cfg)
	if err != nil {
		log.Fatal(err)
	}

	if err := database.AutoMigrate(&account.Account{}); err != nil {
		log.Fatal(err)
	}

	repo := account.NewRepository(database)
	service := account.NewService(repo, cfg.JWTSecret)
	handler := account.NewHandler(service)
	router := router.NewRouter(handler, cfg.JWTSecret)

	log.Fatal(router.Run(fmt.Sprintf(":%d", cfg.AppPort)))
}
