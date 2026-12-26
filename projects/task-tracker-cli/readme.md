# Task Tracker CLI

A simple command line to-do list, built to learn Go. It uses only the standard library.

## Requirements

Go 1.21 or newer: https://go.dev/dl/

## Run

Inside the project folder:

```sh
go run . <command> [arguments]
```

Or build a program once and run it directly:

```sh
go build -o task-tracker
./task-tracker list        # Windows: .\task-tracker.exe list
```

## Commands

| Command                                        | What it does                |
| ---------------------------------------------- | --------------------------- |
| `add "<description>"`                          | Add a new task              |
| `update <id> "<description>"`                  | Change a task's description |
| `delete <id>`                                  | Delete a task               |
| `mark-in-progress <id>`                        | Set status to `in-progress` |
| `mark-done <id>`                               | Set status to `done`        |
| `list`                                         | Show all tasks              |
| `list todo` / `list in-progress` / `list done` | Show tasks with one status  |

Put quotes around a description that has spaces. Without them, only the first word is saved.

## Example

```sh
go run . add "Learn Go"
go run . add "Build a CLI"
go run . mark-in-progress 1
go run . update 2 "Build a better CLI"
go run . mark-done 1
go run . list
go run . delete 2
```

## Data

Tasks are saved in `tasks.json` in the folder you run the command from. The file is created when you add your first task.

## Test

```sh
go test -v
```

## Project files

| File           | Contents                               |
| -------------- | -------------------------------------- |
| `main.go`      | Reads commands and prints results      |
| `task.go`      | The `Task` struct and helper functions |
| `store.go`     | Loads and saves `tasks.json`           |
| `task_test.go` | Tests                                  |
