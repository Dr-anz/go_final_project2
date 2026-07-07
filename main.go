package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"go_final_project2/pkg/api"
	"go_final_project2/pkg/db"
)

func main() {
	// Инициализация БД
	if err := db.Init("scheduler.db"); err != nil {
		log.Printf("Не удалось инициализировать БД: %v", err)
		db.Close()
		os.Exit(1)
	}

	// Гарантия закрытия БД при любом завершении
	defer db.Close()

	// Инициализация API (регистрация обработчиков)
	api.Init()

	// Порт
	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}

	// Статика фронтенда
	webDir := "./web"
	if _, err := os.Stat(webDir); os.IsNotExist(err) {
		log.Printf("Папка %s не найдена. Убедись, что фронтенд лежит в этой папке.", webDir)
		// Сначала закрываем БД, потом выходим
		db.Close()
		os.Exit(1)
	}

	fs := http.FileServer(http.Dir(webDir))
	http.Handle("/", fs)

	addr := ":" + port
	fmt.Printf("Сервер запущен на порту %s. Открывай: http://localhost:%s\n", port, port)

	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Printf("Ошибка запуска сервера: %v", err)
		// defer db.Close() сработает сам при выходе из main
	}
}
