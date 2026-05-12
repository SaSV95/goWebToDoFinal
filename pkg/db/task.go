package db

import (
	"fmt"
	"strconv"
	"time"
)

type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment,omitempty"`
	Repeat  string `json:"repeat,omitempty"`
}

func AddTask(task *Task) (int64, error) {
	queryI := `INSERT INTO scheduler (date, title, comment, repeat) VALUES (?, ?, ?, ?)`
	result, err := dataB.Exec(queryI, task.Date, task.Title, task.Comment, task.Repeat)
	if err != nil {
		return 0, fmt.Errorf("ошибка добавления задачи: %w", err)
	}
	return result.LastInsertId()
}

func DeleteTask(id string) error {
	idInt64, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return fmt.Errorf("неверный формат ID задачи: %w", err)
	}

	queryD := `DELETE FROM scheduler WHERE id = ?`
	res, err := dataB.Exec(queryD, idInt64)
	if err != nil {
		return fmt.Errorf("ошибка удаления задачи: %w", err)
	}

	count, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("ошибка проверки результата удаления: %w", err)
	}
	if count == 0 {
		return fmt.Errorf("задача с ID %s не найдена", id)
	}
	return nil
}

func GetTask(id string) (*Task, error) {
	queryS := `SELECT * FROM scheduler WHERE id = ?`
	var task Task

	err := dataB.QueryRow(queryS, id).Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
	if err != nil {
		return nil, fmt.Errorf("ошибка при получении задачи c ID '%s': %w", id, err)
	}
	return &task, nil
}

func UpdateDate(next string, id string) error {
	idInt64, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return fmt.Errorf("неверный формат ID задачи: %w", err)
	}

	queryU := `UPDATE scheduler SET date = ? WHERE id = ?`
	res, err := dataB.Exec(queryU, next, idInt64)
	if err != nil {
		return fmt.Errorf("ошибка обновления даты: %w", err)
	}

	count, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("ошибка проверки результата обновления даты: %w", err)
	}
	if count == 0 {
		return fmt.Errorf("задача с ID %s не найдена", id)
	}
	return nil
}

func UpdateTask(task *Task) error {
	idInt64, err := strconv.ParseInt(task.ID, 10, 64)
	if err != nil {
		return fmt.Errorf("неверный формат ID задачи: %w", err)
	}

	queryU := `UPDATE scheduler SET date = ?, title = ?, comment = ?, repeat = ? WHERE id = ?`

	res, err := dataB.Exec(queryU, task.Date, task.Title, task.Comment, task.Repeat, idInt64)
	if err != nil {
		return fmt.Errorf("ошибка обновления задачи: %w", err)
	}

	count, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("ошибка проверки результата обновления задачи: %w", err)
	}

	if count == 0 {
		return fmt.Errorf("задача с ID %s не найдена", task.ID)
	}
	return nil
}

func Tasks(limit int, search string) ([]*Task, error) {
	var queryS string
	var queryArgs []any
	if search == "" {
		queryS = `SELECT * FROM scheduler ORDER BY date ASC LIMIT ?`
		queryArgs = append(queryArgs, limit)
	} else {
		t, err := time.ParseInLocation("02.01.2006", search, time.UTC)
		if err != nil {
			sample := "%" + search + "%"
			queryS = `SELECT * FROM scheduler WHERE title LIKE ? OR comment LIKE ? ORDER BY date ASC LIMIT ?`
			queryArgs = append(queryArgs, sample, sample, limit)
		} else {
			dbDate := t.Format("20060102")
			queryS = `SELECT * FROM scheduler WHERE date = ? ORDER BY date ASC LIMIT ?`
			queryArgs = append(queryArgs, dbDate, limit)
		}
	}
	rows, err := dataB.Query(queryS, queryArgs...)
	if err != nil {
		return nil, fmt.Errorf("ошибка выполнения запроса: %w", err)
	}
	defer rows.Close()

	tasks := []*Task{}

	for rows.Next() {
		var task Task

		if err := rows.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat); err != nil {
			return nil, fmt.Errorf("ошибка сканирования строки: %w", err)
		}
		tasks = append(tasks, &task)
	}
	return tasks, nil
}
