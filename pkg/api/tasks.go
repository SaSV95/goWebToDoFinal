package api

import (
	"net/http"

	"github.com/SaSV95/goWebToDoFinal/pkg/db"
)

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("search")

	tasks, err := db.Tasks(50, search)
	if err != nil {
		jsonErr(w, "ошибка получения списка задач", http.StatusInternalServerError)
		return
	}
	writeJson(w, TasksResp{
		Tasks: tasks,
	})
}
