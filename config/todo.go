package config

import (
	"database/sql"
	"fmt"
	"log"
)


func AddTodo(db *sql.DB, title string) {
	_, err := db.Exec("INSERT INTO todos (title, done) VALUES (?, ?)", title, false)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("✅ Added:", title)
}


func ListTodos(db *sql.DB) {
	rows, err := db.Query("SELECT id, title, done FROM todos")
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	fmt.Println("📝 Your Todos:")
	for rows.Next() {
		var id int
		var title string
		var done bool
		rows.Scan(&id, &title, &done)
		status := "❌"
		if done {
			status = "✅"
		}
		fmt.Printf("%d. %s [%s]\n", id, title, status)
	}
}


func MarkDone(db *sql.DB, id int) {
	_, err := db.Exec("UPDATE todos SET done = 1 WHERE id = ?", id)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("✅ Task %d marked as done\n", id)
}

// DeleteTodo removes a task
func DeleteTodo(db *sql.DB, id int) {
	_, err := db.Exec("DELETE FROM todos WHERE id = ?", id)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("🗑️ Deleted task %d\n", id)
}
