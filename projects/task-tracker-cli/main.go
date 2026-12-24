package main

import (
	"fmt"
	"os"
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
		fmt.Println("Adding:", os.Args[2])

	case "update":
		if len(os.Args) < 4 || os.Args[3] == "" {
			fmt.Println("Error: usage is update <id> <description>")
			return
		}
		fmt.Println("Updating:", os.Args[2], "to", os.Args[3])

	case "delete":
		if len(os.Args) < 3 || os.Args[2] == "" {
			fmt.Println("Error: task id cannot be empty")
			return
		}
		fmt.Println("Deleting:", os.Args[2])

	case "mark-in-progress":
		if len(os.Args) < 3 || os.Args[2] == "" {
			fmt.Println("Error: task id cannot be empty")
			return
		}
		fmt.Println("In Progress:", os.Args[2])

	case "mark-done":
		if len(os.Args) < 3 || os.Args[2] == "" {
			fmt.Println("Error: task id cannot be empty")
			return
		}
		fmt.Println("Done:", os.Args[2])

	case "list":
		fmt.Println("You want to list all tasks")

	default:
		fmt.Println("Unknown command:", command)
	}
}
