package main

import (
	"fmt"
	"net/http"
	"os"
	"strconv"

	"github.com/SaSV95/goWebToDoFinal/pkg/api"
	"github.com/SaSV95/goWebToDoFinal/pkg/db"

	_ "modernc.org/sqlite"
)

const portDefault = "7540"

func checkPort(port string) {
	isValid, err := strconv.Atoi(port)
	if err != nil {
		fmt.Printf("ошибка конвертации в номер порта: %v", err)
	}
	if isValid > 65535 || isValid < 1 {
		fmt.Printf("Порт должен быть числом от 1 до 65535 и не занят.\n")
		os.Exit(1)
	}
}

func Run(address string) error {
	api.Init()

	fmt.Printf("Запуск сервера на порту %s\n", address)
	return http.ListenAndServe(address, nil)
}

func main() {
	dbFile := "./scheduler.db"
	dbPath := os.Getenv("TODO_DBFILE")
	if dbPath == "" {
		fmt.Printf("Переменная окружения TODO_DBFILE не определена, используется путь по умолчанию: %s\n", dbFile)
		dbPath = dbFile
	} else {
		fmt.Printf("Определена переменная окружения TODO_DBFILE: %s\n", dbPath)
	}

	err := db.Init(dbPath)
	if err != nil {
		fmt.Printf("ошибка чтения базы данных %s, %v", dbPath, err)
		os.Exit(1)
	}
	defer db.Close()

	fs := http.FileServer(http.Dir("./web"))
	http.Handle("/", fs)

	port := os.Getenv("TODO_PORT")
	if port == portDefault {
		fmt.Printf("Переменная окружения TODO_PORT равна порту по умолчанию: %s\n", portDefault)
	}
	if port == "" {
		checkPort(portDefault)
		fmt.Printf("Переменная окружения TODO_PORT не определена, переключение на порт по умолчанию: %s\n", portDefault)
		port = portDefault
	} else {
		checkPort(port)
		fmt.Printf("Определена переменная окружения TODO_PORT: %s\n", port)
	}

	if os.Getenv("TODO_PASSWORD") == "" {
		fmt.Printf("Переменная окружения TODO_PASSWORD не определена, сервер работает без аутентификации\n")
	} else {
		fmt.Printf("Определена переменная окружения TODO_PASSWORD, проверка аутентификации включена\n")
	}

	err = Run(":" + port)
	if err != nil {
		fmt.Printf("ошибка работы сервера: %v\n", err)
		os.Exit(1)
	}
}
