package db

import (
	"database/sql"
	"fmt"
	"os"
)

var dataB *sql.DB

const schema = `
	CREATE TABLE scheduler (
    	id INTEGER PRIMARY KEY AUTOINCREMENT,
    	date CHAR(8) NOT NULL DEFAULT "",
		title VARCHAR(256) NOT NULL DEFAULT	"",
		comment TEXT NOT NULL DEFAULT "",
		repeat VARCHAR(128) NOT NULL DEFAULT ""
	);

	CREATE INDEX scheduler_date ON scheduler (date);
	`

func Init(dbFile string) error {
	_, err := os.Stat(dbFile)

	var install bool

	if os.IsNotExist(err) {
		install = true
	}

	dataB, err = sql.Open("sqlite", dbFile)
	if err != nil {
		return fmt.Errorf("ошибка открытия базы данных: %w", err)
	}

	if install == true {
		_, err = dataB.Exec(schema)
		if err != nil {
			dataB.Close()
			return fmt.Errorf("ошибка создания таблицы scheduler: %w", err)
		}
	}
	return nil
}

func Close() error {
	if dataB != nil {
		return dataB.Close()
	}
	return nil
}
