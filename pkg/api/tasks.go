package api

import (
	"net/http"
	"strconv"

	"go_final_project2/pkg/db"
)

// TaskItemResp — структура для ОДНОЙ задачи в ответе.
// Важно: ID здесь string, чтобы тест принял его как строку в JSON.
type TaskItemResp struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

const limit = 50

// TasksResp — структура всего ответа: {"tasks": [...]}
type TasksResp struct {
	Tasks []TaskItemResp `json:"tasks"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {

	dbTasks, err := db.Tasks(limit)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}

	// Конвертируем задачи: превращаем int64 ID в string
	respTasks := make([]TaskItemResp, len(dbTasks))
	for i, t := range dbTasks {
		respTasks[i] = TaskItemResp{
			ID:      strconv.Itoa(int(t.ID)),
			Date:    t.Date,
			Title:   t.Title,
			Comment: t.Comment,
			Repeat:  t.Repeat,
		}
	}

	// Возвращаем правильный JSON
	writeJSON(w, TasksResp{
		Tasks: respTasks,
	})
}
