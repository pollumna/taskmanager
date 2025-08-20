package main

import (
	"context"
	"fmt"
	"log"

	"github.com/pollumna/taskmanager/internal/db"
)

func main() {
	cfg, err := db.LoadConfig()
	if err != nil {
		log.Fatal("ошибка загрузки конфига:", err)
	}

	conn, err := db.ConnectDB(cfg)
	if err != nil {
		log.Fatal("ошибка подключения к БД:", err)
	}
	defer conn.Close(context.Background())

	var msg string
	if err := conn.QueryRow(context.Background(), "SELECT 'Привет!'").Scan(&msg); err != nil {
		log.Printf("ошибка запроса: %v", err)
	}
	fmt.Println(msg)
}
