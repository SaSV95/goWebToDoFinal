package api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"time"
)

func signinHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonErr(w, "метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		jsonErr(w, "ошибка чтения тела запроса", http.StatusInternalServerError)
		return
	}

	var jPass struct {
		Password string `json:"password"`
	}
	if err := json.Unmarshal(body, &jPass); err != nil {
		jsonErr(w, "ошибка парсинга пароля JSON", http.StatusBadRequest)
		return
	}

	storedPass := os.Getenv("TODO_PASSWORD")
	if storedPass == "" || jPass.Password != storedPass {
		jsonErr(w, "неверный пароль", http.StatusUnauthorized)
		return
	}

	hash := sha256.Sum256([]byte(jPass.Password))
	payload := tokenPayload{
		Hash: hex.EncodeToString(hash[:]),
		Exp:  time.Now().UTC().Add(8 * time.Hour).Unix(),
	}

	data, _ := json.Marshal(payload)
	token := hex.EncodeToString(data)

	writeJson(w, struct {
		Token string `json:"token"`
	}{Token: token})
}

type tokenPayload struct {
	Hash string `json:"hash"`
	Exp  int64  `json:"exp"`
}

func auth(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pass := os.Getenv("TODO_PASSWORD")
		if len(pass) > 0 {
			var jwt string

			cookie, err := r.Cookie("token")
			if err == nil {
				jwt = cookie.Value
			}

			var isValid bool

			if jwt != "" {
				data, err := hex.DecodeString(jwt)
				if err == nil {
					var payload tokenPayload

					if err := json.Unmarshal(data, &payload); err == nil {
						if time.Now().UTC().Unix() <= payload.Exp {
							hash := sha256.Sum256([]byte(pass))
							expectedHash := hex.EncodeToString(hash[:])
							isValid = (payload.Hash == expectedHash)
						}
					}
				}
			}
			if !isValid {
				http.Error(w, "требуется аутентификация", http.StatusUnauthorized)
				return
			}
		}
		next(w, r)
	})
}
