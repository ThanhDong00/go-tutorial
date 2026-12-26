package main

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"time"
)

func runAdd() error {
	if len(os.Args) < 3 || os.Args[2] == "" {
		return errors.New("task description cannot be empty.")
	}

	tasks, err := loadTasks()
	if err != nil {
		return err
	}

	task := newTask(nextID(tasks), os.Args[2])
	tasks = append(tasks, task)

	if err := saveTasks(tasks); err != nil {
		return err
	}

	fmt.Printf("Added task %d: %s\n", task.ID, task.Description)
	return nil
}

func runUpdate() error {
	id, err := parseID(os.Args)
	if err != nil {
		return err
	}

	if len(os.Args) < 4 || os.Args[3] == "" {
		return errors.New("new description is required")
	}

	tasks, err := loadTasks()
	if err != nil {
		return err
	}

	i := findIndex(tasks, id)
	if i == -1 {
		return fmt.Errorf("task not found: %d", id)
	}

	tasks[i].Description = os.Args[3]
	tasks[i].UpdatedAt = time.Now()

	if err := saveTasks(tasks); err != nil {
		return err
	}

	fmt.Println("Updated task", id)
	return nil
}

func runDelete() error {
	id, err := parseID(os.Args)
	if err != nil {
		return err
	}

	tasks, err := loadTasks()
	if err != nil {
		return err
	}

	i := findIndex(tasks, id)
	if i == -1 {
		return fmt.Errorf("task not found: %d", id)
	}
	tasks = slices.Delete(tasks, i, i+1)

	if err := saveTasks(tasks); err != nil {
		return err
	}

	fmt.Println("Deleted task", id)
	return nil
}

func runMark(command string) error {
	id, err := parseID(os.Args)
	if err != nil {
		return err
	}

	tasks, err := loadTasks()
	if err != nil {
		return err
	}

	i := findIndex(tasks, id)
	if i == -1 {
		return fmt.Errorf("task not found: %d", id)
	}

	if command == "mark-in-progress" {
		tasks[i].Status = "in-progress"
	} else {
		tasks[i].Status = "done"
	}
	tasks[i].UpdatedAt = time.Now()

	if err := saveTasks(tasks); err != nil {
		return err
	}

	fmt.Println("Updated task status", id)
	return nil
}

func runList() error {
	filter := ""
	if len(os.Args) > 2 {
		filter = os.Args[2]
	}

	switch filter {
	case "", "done", "todo", "in-progress":
	default:
		return fmt.Errorf("unknown status: %s", filter)
	}

	tasks, err := loadTasks()
	if err != nil {
		return err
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
	return nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: task-tracker <command>")
		return
	}

	command := os.Args[1]

	var err error

	switch command {
	case "add":
		err = runAdd()
	case "update":
		err = runUpdate()
	case "delete":
		err = runDelete()
	case "mark-in-progress", "mark-done":
		err = runMark(command)
	case "list":
		err = runList()
	default:
		err = fmt.Errorf("unknown command: %s", command)
	}

	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
}
