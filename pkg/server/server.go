package server

import (
	"log"
	"net/http"
	"os"

	"github.com/rudkotimofei/finalissima/pkg/api"
)

const (
	defaultPort = "7540"
	webDir      = "./web"
)

func StartServer() error {
	// Инициализация порта из переменной окружения или настроек
	Port := os.Getenv("TODO_PORT")
	if Port == "" {
		Port = defaultPort
	}
	// инициализация API обработчика
	api.Init()

	// Настраиваем обработчики
	http.Handle("/", http.FileServer(http.Dir(webDir)))

	// Запускаем сервер
	log.Printf("Starting server on port %s", Port)
	return http.ListenAndServe(":"+Port, nil)
}