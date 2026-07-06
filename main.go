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
	// 1. Инициализация БД
	if err := db.Init("scheduler.db"); err != nil {
		log.Fatalf("Не удалось инициализировать БД: %v", err)
	}

	// 2. Инициализация API (регистрация обработчиков)
	api.Init()

	// 3. Порт
	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}

	// 4. Статика фронтенда
	webDir := "./web"
	if _, err := os.Stat(webDir); os.IsNotExist(err) {
		log.Fatalf("Папка %s не найдена. Убедись, что фронтенд лежит в этой папке.", webDir)
	}

	fs := http.FileServer(http.Dir(webDir))
	http.Handle("/", fs)

	addr := ":" + port
	fmt.Printf("Сервер запущен на порту %s. Открывай: http://localhost:%s\n", port, port)
	log.Fatal(http.ListenAndServe(addr, nil))
}
