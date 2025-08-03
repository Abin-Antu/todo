package config

import (
	"database/sql"
	"log"
	"os"

	_ "modernc.org/sqlite"
)

// InitDB connects db
func InitDB() *sql.DB {
	if _, err := os.Stat("config"); os.IsNotExist(err) {
		os.Mkdir("config", 0755)
	}

	dbPath := "config/todos.db"
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		log.Fatal(err)
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS todos (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		done BOOLEAN NOT NULL DEFAULT 0
	)`)
	if err != nil {
		log.Fatal(err)
	}

	return db
}
