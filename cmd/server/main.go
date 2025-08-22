package main

import (
	"github.com/pollumna/taskmanager/internal/db/postgresql"
	"github.com/pollumna/taskmanager/internal/db/postgresql/repository"
	"github.com/pollumna/taskmanager/internal/handlers"
	"github.com/pollumna/taskmanager/internal/services"
	"log"
)

func main() {
	cfg, err := postgresql.LoadConfig()
	if err != nil {
		log.Fatal("ошибка загрузки конфига:", err)
	}

	pool, err := postgresql.ConnectDB(cfg)
	if err != nil {
		log.Fatal("ошибка подключения к БД:", err)
	}
	defer pool.Close()

	userRepo := repository.NewUserPostgresRepo(pool)
	userService := services.NewUserService(userRepo)
	userHandler := handlers.NewUserHandler(userService)

}
