package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/google/uuid"
)

type TaskStatus string

const (
	Todo       TaskStatus = "todo"
	InProgress TaskStatus = "in-progress"
	Done       TaskStatus = "done"
)

const filePath = "./data.json"

type Task struct {
	ID        string     `json:"id"`
	Note      string     `json:"note"`
	Status    TaskStatus `json:"status"`
	CreatedAt string     `json:"created_at"`
	UpdatedAt string     `json:"updated_at"`
}

func getJSONData() ([]Task, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	var parsedTask []Task
	err = json.Unmarshal(data, &parsedTask)
	if err != nil {
		return nil, err
	}

	return parsedTask, nil
}

func saveJSONData(tasks []Task) {
	data, err := json.Marshal(tasks)
	if err != nil {
		panic(err)
	}

	os.WriteFile(filePath, data, 0644)
}

func AddTask(note string) {
	tasks, err := getJSONData()

	if err != nil {
		panic(err)
	}

	newTask := &Task{
		ID:        uuid.NewString(),
		Note:      note,
		Status:    Todo,
		CreatedAt: time.Now().Format("2006-01-02 15:04:05"),
		UpdatedAt: time.Now().Format("2006-01-02 15:04:05"),
	}

	tasks = append(tasks, *newTask)
	saveJSONData(tasks)

	log.Printf("Task added successfully (ID: %s)", newTask.ID)
}

func UpdateTask(note string, id string) {
	tasks, err := getJSONData()
	if err != nil {
		panic(err)
	}

	for i, t := range tasks {
		if t.ID == id {
			tasks[i] = Task{
				ID:        t.ID,
				Status:    t.Status,
				CreatedAt: t.CreatedAt,
				UpdatedAt: time.Now().Format("2006-01-02 15:04:05"),
				Note:      note,
			}
			saveJSONData(tasks)
			log.Printf("Task updated successfully (ID: %s)", id)
			return
		}
	}

	log.Printf("Task not found (ID: %s)", id)
}

func DeleteTask(id string) {
	tasks, err := getJSONData()

	if err != nil {
		panic(err)
	}

	for i, task := range tasks {
		if task.ID == id {
			tasks = append(tasks[:i], tasks[i+1:]...)
			saveJSONData(tasks)
			log.Printf("Task deleted successfully (ID: %s)", id)
			return
		}
	}

	log.Printf("Task not found (ID: %s)", id)
}

func ChangeStatus(id string, status TaskStatus) {
	tasks, err := getJSONData()

	if err != nil {
		panic(err)
	}

	for i, task := range tasks {
		if task.ID == id {
			tasks[i] = Task{
				ID:        task.ID,
				Note:      task.Note,
				Status:    status,
				CreatedAt: task.CreatedAt,
				UpdatedAt: time.Now().Format("2006-01-02 15:04:05"),
			}
			saveJSONData(tasks)
			log.Printf("Task status changed to '%s' (ID: %s)", status, id)
			return
		}
	}

	log.Printf("Task not found (ID: %s)", id)
}

func ListTasks(filters ...TaskStatus) {
	tasks, err := getJSONData()
	if err != nil {
		panic(err)
	}

	var filter TaskStatus
	if len(filters) > 0 {
		filter = TaskStatus(filters[0])
	}

	for _, task := range tasks {
		if filter != "" && task.Status != filter {
			continue
		}

		fmt.Printf(
			"[%s] %s\nID: %s\nCreated: %s\n\n",
			task.Status,
			task.Note,
			task.ID,
			task.CreatedAt,
		)
	}
}

func main() {
	args := os.Args

	if len(args) < 2 {
		log.Fatal("missing command")
	}

	command := args[1]

	switch command {
	case "add":
		if len(args) < 3 {
			log.Fatal("missing task description")
		}

		AddTask(args[2])
	case "update":
		if len(args) < 4 {
			log.Fatal("usage: main.exe update <id> <task>")
		}
		UpdateTask(args[3], args[2])
	case "delete":
		if len(args) < 3 {
			log.Fatal("missing task id")
		}
		DeleteTask(args[2])
	case "mark-in-progress":
		if len(args) < 3 {
			log.Fatal("missing task id")
		}
		ChangeStatus(args[2], InProgress)
	case "mark-done":
		if len(args) < 3 {
			log.Fatal("missing task id")
		}
		ChangeStatus(args[2], Done)
	case "list":
		if len(args) < 3 {
			ListTasks()
			return
		}
		switch args[2] {
		case "todo":
			ListTasks(Todo)
		case "done":
			ListTasks(Done)
		case "in-progress":
			ListTasks(InProgress)
		default:
			log.Fatal("invalid status")
		}
	default:
		log.Fatalf("unknown command: %s", command)
	}
}
