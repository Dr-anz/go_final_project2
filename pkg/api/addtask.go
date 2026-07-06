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
	var task db.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJSON(w, map[string]string{"error": "ошибка десериализации JSON"})
		return
	}

	if task.Title == "" {
		writeJSON(w, map[string]string{"error": "не указан заголовок задачи"})
		return
	}

	if task.Repeat != "" {
		parts := strings.Split(strings.TrimSpace(task.Repeat), " ")
		rule := parts[0]

		switch rule {
		case "d":
			// Для 'd' обязательно должно быть число после пробела
			if len(parts) != 2 {
				writeJSON(w, map[string]string{"error": "неверный формат правила повторения: для 'd' требуется интервал (например, 'd 5')"})
				return
			}
			_, err := strconv.Atoi(parts[1])
			if err != nil {
				writeJSON(w, map[string]string{"error": "интервал для 'd' должен быть числом"})
				return
			}
		case "y":
			// Для 'y' число не обязательно, но если оно есть - оно должно быть корректным
			if len(parts) > 1 {
				_, err := strconv.Atoi(parts[1])
				if err != nil {
					writeJSON(w, map[string]string{"error": "интервал для 'y' должен быть числом"})
					return
				}
			}
		default:
			// Сюда попадут "w", "ooops" и любые другие неизвестные правила
			writeJSON(w, map[string]string{"error": "неподдерживаемый тип повторения"})
			return
		}
	}

	now := time.Now()
	if err := checkDate(&task, now); err != nil {
		// Сюда попадают ошибки формата даты (например, 28.01.2024)
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}

	id, err := db.AddTask(&task)
	if err != nil {
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, map[string]string{"id": strconv.FormatInt(id, 10)})
}
