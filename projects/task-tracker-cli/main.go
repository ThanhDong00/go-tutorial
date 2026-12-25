package main

import (
	"fmt"
	"os"
	"slices"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: task-tracker <command>")
		return
	}

	command := os.Args[1]

	switch command {
	case "add":
		if len(os.Args) < 3 || os.Args[2] == "" {
			fmt.Println("Error: task description cannot be empty")
			return
		}

		tasks, err := loadTasks()
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		task := newTask(nextID(tasks), os.Args[2])
		tasks = append(tasks, task)

		if err := saveTasks(tasks); err != nil {
			fmt.Println("Error:", err)
			return
		}

		fmt.Printf("Added task %d: %s\n", task.ID, task.Description)

	case "update":
		id, err := parseID(os.Args)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		if len(os.Args) < 4 || os.Args[3] == "" {
			fmt.Println("Error: new description is required.")
			return
		}

		tasks, err := loadTasks()
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		i := findIndex(tasks, id)
		if i == -1 {
			fmt.Println("Error: task not found.", id)
			return
		}

		tasks[i].Description = os.Args[3]
		tasks[i].UpdatedAt = time.Now()

		if err := saveTasks(tasks); err != nil {
			fmt.Println("Error:", err)
			return
		}

		fmt.Println("Updated task", id)

	case "delete":
		id, err := parseID(os.Args)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		tasks, err := loadTasks()
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		i := findIndex(tasks, id)
		if i == -1 {
			fmt.Println("Error: task not found:", id)
			return
		}
		tasks = slices.Delete(tasks, i, i+1)

		if err := saveTasks(tasks); err != nil {
			fmt.Println("Error:", err)
			return
		}

		fmt.Println("Deleted task", id)

	case "mark-in-progress", "mark-done":
		id, err := parseID(os.Args)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		tasks, err := loadTasks()
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		i := findIndex(tasks, id)
		if i == -1 {
			fmt.Println("Error: task not found.", id)
			return
		}

		if command == "mark-in-progress" {
			tasks[i].Status = "in-progress"
		} else {
			tasks[i].Status = "done"
		}
		tasks[i].UpdatedAt = time.Now()

		if err := saveTasks(tasks); err != nil {
			fmt.Println("Error:", err)
			return
		}

		fmt.Println("Updated task status", id)

	case "list":
		filter := ""
		if len(os.Args) > 2 {
			filter = os.Args[2]
		}

		switch filter {
		case "", "done", "todo", "in-progress":
		default:
			fmt.Println("Error: unknown status:", filter)
			return
		}

		tasks, err := loadTasks()
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		printedCount := 0
		for _, t := range tasks {
			if filter != "" && t.Status != filter {
				continue
			}

			fmt.Printf("%-4d %-12s %s\n", t.ID, t.Status, t.Description)
			printedCount++
		}

		if printedCount == 0 {
			fmt.Println("No tasks found.")
		}

	default:
		fmt.Println("Unknown command:", command)
	}
}
