package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go_final_project2/pkg/db"
)

func writeJSON(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, "ошибка сериализации JSON", http.StatusInternalServerError)
	}
}

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	// Ставим заголовок один раз в самом начале
	w.Header().Set("Content-Type", "application/json")

	var task db.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		writeJSON(w, map[string]string{"error": "ошибка десериализации JSON"})
		return
	}

	if task.Title == "" {
		w.WriteHeader(http.StatusBadRequest)
		writeJSON(w, map[string]string{"error": "не указан заголовок задачи"})
		return
	}

	if task.Repeat != "" {
		parts := strings.Split(strings.TrimSpace(task.Repeat), " ")

		if len(parts) == 0 || parts[0] == "" {
			w.WriteHeader(http.StatusBadRequest)
			writeJSON(w, map[string]string{"error": "неверный формат правила повторения"})
			return
		}

		rule := parts[0]

		switch rule {
		case "d":
			if len(parts) != 2 {
				w.WriteHeader(http.StatusBadRequest)
				writeJSON(w, map[string]string{"error": "неверный формат правила повторения: для 'd' требуется интервал (например, 'd 5')"})
				return
			}
			_, err := strconv.Atoi(parts[1])
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				writeJSON(w, map[string]string{"error": "интервал для 'd' должен быть числом"})
				return
			}
		case "y":
			if len(parts) > 1 {
				_, err := strconv.Atoi(parts[1])
				if err != nil {
					w.WriteHeader(http.StatusBadRequest)
					writeJSON(w, map[string]string{"error": "интервал для 'y' должен быть числом"})
					return
				}
			}
		default:
			w.WriteHeader(http.StatusBadRequest)
			writeJSON(w, map[string]string{"error": "неподдерживаемый тип повторения"})
			return
		}
	}

	now := time.Now()
	if err := checkDate(&task, now); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}

	id, err := db.AddTask(&task)
	if err != nil {
		// ТОЛЬКО здесь 500 — это проблема сервера/БД, а не клиента
		w.WriteHeader(http.StatusInternalServerError)
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}

	// Успех: 201, потому что POST создал новый ресурс
	w.WriteHeader(http.StatusCreated)
	writeJSON(w, map[string]string{"id": strconv.FormatInt(id, 10)})
}
