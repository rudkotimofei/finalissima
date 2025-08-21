package main

import (
	"log"
	"os"

	"github.com/rudkotimofei/finalissima/pkg/db"
	"github.com/rudkotimofei/finalissima/pkg/server"
)

func main() {
	// Инициализация пути к файлу из переменной окружения или настроек
	dbFile := os.Getenv("TODO_DBFILE")
	if dbFile == "" {
		dbFile = "scheduler.db"
	}
	// Инициализация базы данных
	if err := db.Init(dbFile); err != nil {
		log.Printf("Database initialization warning: %v", err)
	}
	defer db.GetDB().Close()

	// Запуск веб-сервера
	if err := server.StartServer(); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
