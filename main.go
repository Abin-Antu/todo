package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"todo-app/config"
)

func main() {
	db := config.InitDB()
	defer db.Close()

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n📝 TODO MENU")
		fmt.Println("1. Add Todo")
		fmt.Println("2. List Todos")
		fmt.Println("3. Mark Todo as Done")
		fmt.Println("4. Delete Todo")
		fmt.Println("5. Exit")
		fmt.Print("Enter choice (1-5): ")

		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		switch input {
		case "1":
			fmt.Print("Enter task title: ")
			title, _ := reader.ReadString('\n')
			title = strings.TrimSpace(title)
			config.AddTodo(db, title)

		case "2":
			config.ListTodos(db)

		case "3":
			fmt.Print("Enter ID to mark as done: ")
			idStr, _ := reader.ReadString('\n')
			idStr = strings.TrimSpace(idStr)
			id, err := strconv.Atoi(idStr)
			if err != nil {
				fmt.Println("❌ Invalid ID.")
				continue
			}
			config.MarkDone(db, id)

		case "4":
			fmt.Print("Enter ID to delete: ")
			idStr, _ := reader.ReadString('\n')
			idStr = strings.TrimSpace(idStr)
			id, err := strconv.Atoi(idStr)
			if err != nil {
				fmt.Println("❌ Invalid ID.")
				continue
			}
			config.DeleteTodo(db, id)

		case "5":
			fmt.Println("👋 Exiting. Goodbye!")
			return

		default:
			fmt.Println("❌ Invalid choice. Please enter 1-5.")
		}
	}
}
