package api

import (
	"encoding/json"
	"net/http"
)

func writeJson(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")

	jsonD, err := json.Marshal(data)
	if err != nil {
		jsonErr(w, "ошибка сервера", http.StatusInternalServerError)
		return
	}
	w.Write(jsonD)
}

func jsonErr(w http.ResponseWriter, message string, status int) {
	w.WriteHeader(status)
	writeJson(w, struct {
		Error string `json:"error"`
	}{Error: message})
}
