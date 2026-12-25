package main

import (
	"errors"
	"strconv"
	"time"
)

type Task struct {
	ID          int       `json:"id"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

func newTask(id int, description string) Task {
	now := time.Now()

	return Task{
		ID:          id,
		Description: description,
		Status:      "todo",
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

func nextID(tasks []Task) int {
	maxID := 0

	for _, t := range tasks {
		maxID = max(t.ID, maxID)
	}

	return maxID + 1
}

func parseID(args []string) (int, error) {
	if len(args) < 3 {
		return 0, errors.New("task id is required")
	}

	return strconv.Atoi(args[2])
}

// findIndex returns the position of a task, or -1 if it is not there.
func findIndex(tasks []Task, id int) int {
	for i, t := range tasks {
		if t.ID == id {
			return i
		}
	}

	return -1
}
