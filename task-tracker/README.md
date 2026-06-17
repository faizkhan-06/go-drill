# Task Tracker CLI

A simple command-line Task Tracker built with Go that stores tasks in a local JSON file.

This project allows you to:

* Add tasks
* Update tasks
* Delete tasks
* Mark tasks as in progress
* Mark tasks as done
* List all tasks
* Filter tasks by status

## Features

* Persistent storage using JSON
* UUID-based task IDs
* Task status tracking
* Created and updated timestamps
* Simple CLI interface
* No external database required

---

## Installation

### Clone the repository

```bash
git clone <your-repository-url>
cd task-tracker
```

### Install dependencies

```bash
go mod tidy
```

### Build

```bash
go build -o task-tracker
```

---

## Data Storage

Tasks are stored in:

```text
data.json
```

Example:

```json
[
  {
    "id": "5a9c1b4d-1234-5678-90ab-abcdef123456",
    "note": "Buy groceries",
    "status": "todo",
    "created_at": "2026-06-17 18:30:00",
    "updated_at": "2026-06-17 18:30:00"
  }
]
```

---

## Usage

### Add a task

```bash
task-tracker add "Buy groceries"
```

Example output:

```text
Task added successfully (ID: 5a9c1b4d-1234-5678-90ab-abcdef123456)
```

---

### Update a task

```bash
task-tracker update <task-id> "Updated task description"
```

Example:

```bash
task-tracker update 5a9c1b4d-1234-5678-90ab-abcdef123456 "Buy groceries and milk"
```

---

### Delete a task

```bash
task-tracker delete <task-id>
```

Example:

```bash
task-tracker delete 5a9c1b4d-1234-5678-90ab-abcdef123456
```

---

### Mark a task as in progress

```bash
task-tracker mark-in-progress <task-id>
```

Example:

```bash
task-tracker mark-in-progress 5a9c1b4d-1234-5678-90ab-abcdef123456
```

---

### Mark a task as done

```bash
task-tracker mark-done <task-id>
```

Example:

```bash
task-tracker mark-done 5a9c1b4d-1234-5678-90ab-abcdef123456
```

---

### List all tasks

```bash
task-tracker list
```

Example output:

```text
[todo] Buy groceries
ID: 5a9c1b4d-1234-5678-90ab-abcdef123456
Created: 2026-06-17 18:30:00
```

---

### List tasks by status

#### Todo

```bash
task-tracker list todo
```

#### In Progress

```bash
task-tracker list in-progress
```

#### Done

```bash
task-tracker list done
```

---

## Available Commands

| Command            | Description                |
| ------------------ | -------------------------- |
| `add`              | Add a new task             |
| `update`           | Update an existing task    |
| `delete`           | Delete a task              |
| `mark-in-progress` | Mark a task as in progress |
| `mark-done`        | Mark a task as done        |
| `list`             | List all tasks             |
| `list todo`        | List todo tasks            |
| `list in-progress` | List in-progress tasks     |
| `list done`        | List completed tasks       |

---

## Project Structure

```text
.
├── main.go
├── data.json
├── go.mod
├── go.sum
└── README.md
```

---

## Requirements

* Go 1.22+ (or newer)

---

## Future Improvements

* Better error handling
* Colored terminal output
* Search tasks by keyword
* Due dates
* Task priorities
* Unit tests
* Export tasks to CSV

---

## License

This project is open source and available under the MIT License.
