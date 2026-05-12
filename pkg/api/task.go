package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/SaSV95/goWebToDoFinal/pkg/db"
)

func taskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		addTaskHandler(w, r)

	case http.MethodGet:
		getTaskHandler(w, r)

	case http.MethodPut:
		updateTaskHandler(w, r)

	case http.MethodDelete:
		deleteTaskHandler(w, r)

	default:
		http.Error(w, "метод не найден", http.StatusMethodNotAllowed)
	}
}

func checkDate(task *db.Task) error {
	now := time.Now().UTC()

	if task.Date == "" {
		task.Date = now.Format(DateForm)
	}

	t, err := time.ParseInLocation(DateForm, task.Date, time.UTC)
	if err != nil {
		return fmt.Errorf("неверный формат даты, требуется '%s': %w", DateForm, err)
	}

	var next string
	if task.Repeat != "" {
		next, err = NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return fmt.Errorf("неверный формат правила повторения: %w", err)
		}
	}

	tDate := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	nowDate := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	if afterNow(nowDate, tDate) {
		if len(task.Repeat) == 0 {
			task.Date = now.Format(DateForm)
		} else {
			task.Date = next
		}
	}
	return nil
}

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		jsonErr(w, "ошибка чтения тела запроса", http.StatusInternalServerError)
		return
	}

	var task db.Task
	if err := json.Unmarshal(body, &task); err != nil {
		jsonErr(w, "ошибка десериализации JSON", http.StatusBadRequest)
		return
	}

	if task.Title == "" {
		jsonErr(w, "пустой заголовок задачи", http.StatusBadRequest)
		return
	}
	if err := checkDate(&task); err != nil {
		jsonErr(w, err.Error(), http.StatusBadRequest)
		return
	}

	taskToDB, err := db.AddTask(&task)
	if err != nil {
		jsonErr(w, "ошибка сохранения задачи в базу данных", http.StatusInternalServerError)
		return
	}
	writeJson(w, struct {
		ID string `json:"id"`
	}{ID: strconv.FormatInt(taskToDB, 10)})
}

func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		jsonErr(w, "id обязателен", http.StatusBadRequest)
		return
	}
	task, err := db.GetTask(id)
	if err != nil {
		jsonErr(w, "ошибка получения задачи", http.StatusInternalServerError)
		return
	}
	writeJson(w, task)
}

func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		jsonErr(w, "ошибка чтения тела запроса", http.StatusInternalServerError)
		return
	}

	var task db.Task
	if err := json.Unmarshal(body, &task); err != nil {
		jsonErr(w, "ошибка десериализации JSON", http.StatusBadRequest)
		return
	}

	if task.ID == "" {
		jsonErr(w, "ID задачи обязателен для обновления", http.StatusBadRequest)
		return
	}
	if task.Title == "" {
		jsonErr(w, "пустой заголовок задачи", http.StatusBadRequest)
		return
	}

	if err := checkDate(&task); err != nil {
		jsonErr(w, err.Error(), http.StatusBadRequest)
		return
	}

	err = db.UpdateTask(&task)
	if err != nil {
		jsonErr(w, "ошибка обновления задачи в базе данных", http.StatusInternalServerError)
		return
	}
	writeJson(w, struct {
		ID string `json:"id"`
	}{ID: task.ID})
}

func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		jsonErr(w, "id обязателен", http.StatusBadRequest)
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		jsonErr(w, "ошибка получения задачи", http.StatusNotFound)
		return
	}

	if task.Repeat == "" {
		if err := db.DeleteTask(id); err != nil {
			jsonErr(w, "ошибка удаления одноразовой задачи", http.StatusInternalServerError)
			return
		}
		writeJson(w, struct{}{})
		return
	}

	next, err := NextDate(time.Now().UTC(), task.Date, task.Repeat)
	if err != nil {
		jsonErr(w, "ошибка расчёта периодически следующей даты", http.StatusInternalServerError)
		return
	}

	if err := db.UpdateDate(next, id); err != nil {
		jsonErr(w, "ошибка обновления даты в базе данных", http.StatusInternalServerError)
		return
	}
	writeJson(w, struct{}{})
}

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		jsonErr(w, "id обязателен", http.StatusBadRequest)
		return
	}

	if err := db.DeleteTask(id); err != nil {
		jsonErr(w, "задача не найдена", http.StatusNotFound)
		return
	}

	writeJson(w, struct{}{})
}
