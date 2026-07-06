package db

import (
	"database/sql"
	"fmt"
	"strconv"
)

// Task — структура задачи она нужна и для БД, и для JSON.
type Task struct {
	ID      int64  `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

func Tasks(limit int) ([]*Task, error) {
	query := `
		SELECT id, date, title, comment, repeat
		FROM scheduler
		ORDER BY date ASC, id ASC
		LIMIT ?
	`

	rows, err := DB.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []*Task
	for rows.Next() {
		t := &Task{}
		err := rows.Scan(&t.ID, &t.Date, &t.Title, &t.Comment, &t.Repeat)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Если задач нет — возвращаем пустой слайс ([]), а не nil.
	// Это нужно, чтобы JSON был {"tasks":[]}, а не {"tasks":null}.
	if tasks == nil {
		tasks = []*Task{}
	}
	return tasks, nil
}

func GetTask(idStr string) (*Task, error) {
	taskID, err := strconv.Atoi(idStr)
	if err != nil {
		return nil, fmt.Errorf("некорректный ID задачи: %w", err)
	}

	query := `SELECT id, date, title, comment, repeat FROM scheduler WHERE id = ?`
	var t Task
	err = DB.QueryRow(query, taskID).Scan(&t.ID, &t.Date, &t.Title, &t.Comment, &t.Repeat)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("задача не найдена")
	}
	if err != nil {
		return nil, err
	}

	return &t, nil
}

func UpdateTask(task *Task) error {
	query := `UPDATE scheduler SET date=?, title=?, comment=?, repeat=? WHERE id=?`
	res, err := DB.Exec(query, task.Date, task.Title, task.Comment, task.Repeat, task.ID)
	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("не удалось обновить задачу: ID не найден")
	}

	return nil
}

func DeleteTask(idStr string) error {
	taskID, err := strconv.Atoi(idStr)
	if err != nil {
		return fmt.Errorf("некорректный ID задачи: %w", err)
	}

	query := `DELETE FROM scheduler WHERE id = ?`
	res, err := DB.Exec(query, taskID)
	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("задача с ID %d не найдена", taskID)
	}

	return nil
}
