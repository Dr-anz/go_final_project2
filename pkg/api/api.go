package api

import (
	"encoding/json"
	"go_final_project2/pkg/db"
	"net/http"
	"strconv"
	"time"
)

func Init() {
	http.HandleFunc("/api/nextdate", nextDateHandler)
	http.HandleFunc("/api/task", taskHandler)
	http.HandleFunc("/api/tasks", tasksHandler)
	http.HandleFunc("/api/task/done", taskDoneHandler)
}

func taskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		addTaskHandler(w, r)
	case http.MethodGet:
		handleGetTask(w, r)
	case http.MethodPut:
		handlePutTask(w, r)
	case http.MethodDelete:
		handleDeleteTask(w, r)
	default:
		http.Error(w, "метод не поддерживается", http.StatusMethodNotAllowed)
	}
}

func handleGetTask(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, map[string]string{"error": "Не указан идентификатор"})
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		msg := err.Error()
		if msg == "задача не найдена" {
			msg = "Задача не найдена"
		}
		writeJSON(w, map[string]string{"error": msg})
		return
	}

	responseTask := struct {
		ID      string `json:"id"`
		Date    string `json:"date"`
		Title   string `json:"title"`
		Comment string `json:"comment"`
		Repeat  string `json:"repeat"`
	}{
		ID:      strconv.Itoa(int(task.ID)),
		Date:    task.Date,
		Title:   task.Title,
		Comment: task.Comment,
		Repeat:  task.Repeat,
	}

	writeJSON(w, responseTask)
}

func handlePutTask(w http.ResponseWriter, r *http.Request) {
	type rawTask struct {
		ID      string `json:"id"`
		Date    string `json:"date"`
		Title   string `json:"title"`
		Comment string `json:"comment"`
		Repeat  string `json:"repeat"`
	}

	var raw rawTask
	if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
		writeJSON(w, map[string]string{"error": "ошибка десериализации JSON"})
		return
	}

	// Базовые проверки полей
	if raw.ID == "" {
		writeJSON(w, map[string]string{"error": "поле id обязательно"})
		return
	}
	if raw.Title == "" {
		writeJSON(w, map[string]string{"error": "не указан заголовок задачи"})
		return
	}

	taskID, err := strconv.Atoi(raw.ID)
	if err != nil {
		writeJSON(w, map[string]string{"error": "некорректный формат ID"})
		return
	}

	const dateFormat = "20060102"

	// ВАЖНО: Сначала проверяем формат даты.
	// time.Parse вернёт ошибку, если дата в формате DD.MM.YYYY (например, 28.01.2024).
	_, err = time.Parse(dateFormat, raw.Date)
	if err != nil {
		// Именно эту ошибку и ждёт твой тест в task_6_test.go:95
		writeJSON(w, map[string]string{"error": "неверный формат даты"})
		return
	}

	// Теперь, когда мы уверены, что формат верный, можно сравнивать строки
	now := time.Now()
	todayStr := now.Format(dateFormat)

	if raw.Date < todayStr {
		writeJSON(w, map[string]string{"error": "дата не может быть в прошлом"})
		return
	}

	dbTask := &db.Task{
		ID:      int64(taskID),
		Date:    raw.Date,
		Title:   raw.Title,
		Comment: raw.Comment,
		Repeat:  raw.Repeat,
	}

	err = db.UpdateTask(dbTask)
	if err != nil {
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}

	// Успех: пустой JSON
	writeJSON(w, map[string]interface{}{})
}

func taskDoneHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, map[string]string{"error": "не указан идентификатор задачи"})
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		msg := err.Error()
		if msg == "задача не найдена" {
			msg = "Задача не найдена"
		}
		writeJSON(w, map[string]string{"error": msg})
		return
	}

	if task.Repeat == "" {
		err = db.DeleteTask(id)
		if err != nil {
			writeJSON(w, map[string]string{"error": err.Error()})
			return
		}

		writeJSON(w, map[string]interface{}{})
		return
	}

	nextDateStr, err := calcNextTaskDate(task.Date, task.Repeat)
	if err != nil {
		writeJSON(w, map[string]string{"error": "некорректное правило повторения"})
		return
	}

	err = db.UpdateDate(task.ID, nextDateStr)
	if err != nil {
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, map[string]interface{}{})
}

func handleDeleteTask(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, map[string]string{"error": "не указан идентификатор задачи"})
		return
	}

	err := db.DeleteTask(id)
	if err != nil {
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, map[string]interface{}{})
}
