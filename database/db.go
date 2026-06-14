package database

import (
	"database/sql"
	"fmt"
	"log"

	"task-manager/models"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func InitDB() {
	connStr := "host=localhost port=5432 user=postgres password=Sosna dbname=taskmanager sslmode=disable"

	var err error
	DB, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Failed to open database connection:", err)
	}

	// Проверяем подключение
	if err = DB.Ping(); err != nil {
		log.Fatal("Failed to ping database:", err)
	}

	createTable()
	log.Println("Database connected successfully")
}

func createTable() {
	query := `
	CREATE TABLE IF NOT EXISTS tasks (
		id SERIAL PRIMARY KEY,
		title VARCHAR(255) NOT NULL,
		description TEXT,
		status VARCHAR(50) DEFAULT 'pending' CHECK (status IN ('pending', 'in_progress', 'completed')),
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)`

	_, err := DB.Exec(query)
	if err != nil {
		log.Fatal("Failed to create table:", err)
	}
}

func GetAllTasks(status string) ([]models.Task, error) {
	var rows *sql.Rows
	var err error

	if status != "" {
		rows, err = DB.Query("SELECT id, title, description, status, created_at, updated_at FROM tasks WHERE status = $1 ORDER BY created_at DESC", status)
	} else {
		rows, err = DB.Query("SELECT id, title, description, status, created_at, updated_at FROM tasks ORDER BY created_at DESC")
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []models.Task
	for rows.Next() {
		var task models.Task
		if err := rows.Scan(&task.ID, &task.Title, &task.Description, &task.Status, &task.CreatedAt, &task.UpdatedAt); err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}

	if tasks == nil {
		tasks = []models.Task{}
	}

	return tasks, nil
}

func GetTaskByID(id int) (*models.Task, error) {
	var task models.Task
	err := DB.QueryRow("SELECT id, title, description, status, created_at, updated_at FROM tasks WHERE id = $1", id).
		Scan(&task.ID, &task.Title, &task.Description, &task.Status, &task.CreatedAt, &task.UpdatedAt)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &task, nil
}

func CreateTask(task models.CreateTaskInput) (*models.Task, error) {
	if task.Status == "" {
		task.Status = "pending"
	}

	var newTask models.Task
	err := DB.QueryRow(
		"INSERT INTO tasks (title, description, status) VALUES ($1, $2, $3) RETURNING id, title, description, status, created_at, updated_at",
		task.Title, task.Description, task.Status,
	).Scan(&newTask.ID, &newTask.Title, &newTask.Description, &newTask.Status, &newTask.CreatedAt, &newTask.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return &newTask, nil
}

func UpdateTask(id int, task models.UpdateTaskInput) (*models.Task, error) {
	existingTask, err := GetTaskByID(id)
	if err != nil {
		return nil, err
	}
	if existingTask == nil {
		return nil, nil
	}

	if task.Title != "" {
		existingTask.Title = task.Title
	}
	if task.Description != "" {
		existingTask.Description = task.Description
	}
	if task.Status != "" {
		existingTask.Status = task.Status
	}

	var updatedTask models.Task
	err = DB.QueryRow(
		"UPDATE tasks SET title=$1, description=$2, status=$3, updated_at=CURRENT_TIMESTAMP WHERE id=$4 RETURNING id, title, description, status, created_at, updated_at",
		existingTask.Title, existingTask.Description, existingTask.Status, id,
	).Scan(&updatedTask.ID, &updatedTask.Title, &updatedTask.Description, &updatedTask.Status, &updatedTask.CreatedAt, &updatedTask.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return &updatedTask, nil
}

func DeleteTask(id int) error {
	result, err := DB.Exec("DELETE FROM tasks WHERE id = $1", id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("task not found")
	}

	return nil
}
