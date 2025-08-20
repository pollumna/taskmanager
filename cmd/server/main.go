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

	pool, err := db.ConnectDB(cfg)
	if err != nil {
		log.Fatal("ошибка подключения к БД:", err)
	}
	defer pool.Close()

	var msg string
	if err := pool.QueryRow(context.Background(), "SELECT 'Привет!'").Scan(&msg); err != nil {
		log.Printf("ошибка запроса: %v", err)
	}
	fmt.Println(msg)

	//err = db.CreateUser(context.Background(), models.User{Email: "dfdf", PasswordHash: "dfjknksdnfkjd"}, pool)
	//if err != nil {
	//	return
	//}

	//user, err := db.GetUser(context.Background(), 1, pool)
	//if err != nil {
	//	return
	//}
	//fmt.Println(user)
}
