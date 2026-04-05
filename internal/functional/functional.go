package functional

import (
	"database/sql"

	_ "github.com/mattn/go-sqlite3"
)

type Task struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`
	Priority    string `json:"priority"`
	DueDate     string `json:"due_date"`
}

func InitDB(filepath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", filepath)
	if err != nil {
		return nil, err
	}

	schema := `
	PRAGMA foreign_keys = ON;

	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		login TEXT UNIQUE NOT NULL,
		password_hash TEXT NOT NULL,
		name TEXT,
		email TEXT,
		role TEXT
	);

	CREATE TABLE IF NOT EXISTS tasks (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		description TEXT,
		status TEXT DEFAULT 'Новая',
		priority TEXT DEFAULT 'Средний',
		due_date TEXT,
		user_id INTEGER,
		FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS comments (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		task_id INTEGER NOT NULL,
		user_id INTEGER NOT NULL,
		content TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (task_id) REFERENCES tasks (id) ON DELETE CASCADE,
		FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
	);`

	_, err = db.Exec(schema)
	if err != nil {
		return nil, err
	}

	return db, nil
}

func CreateTask(db *sql.DB, title string, description string, dueDate string, priority string) (int64, error) {
	query := `INSERT INTO tasks (title, description, due_date, priority, status) VALUES (?, ?, ?, ?, 'Новая')`

	result, err := db.Exec(query, title, description, dueDate, priority)
	if err != nil {
		return 0, err
	}

	return result.LastInsertId()
}

func ListTasks(db *sql.DB) ([]Task, error) {
	query := `SELECT id, title, description, due_date, priority, status FROM tasks`

	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []Task
	for rows.Next() {
		var task Task
		err = rows.Scan(&task.ID, &task.Title, &task.Description, &task.DueDate, &task.Priority, &task.Status)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	return tasks, rows.Err()
}

func GetTask(db *sql.DB, id int64) (*Task, error) {
	query := `SELECT id, title, description, due_date, priority, status FROM tasks WHERE id = ?`

	row := db.QueryRow(query, id)

	var task Task
	err := row.Scan(&task.ID, &task.Title, &task.Description, &task.DueDate, &task.Priority, &task.Status)
	if err != nil {
		return nil, err
	}

	return &task, nil
}

func UpdateTaskStatus(db *sql.DB, id int64, newStatus string) error {
	query := `UPDATE tasks SET status = ? WHERE id = ?`
	_, err := db.Exec(query, newStatus, id)
	return err
}

func DeleteTask(db *sql.DB, id int64) error {
	query := `DELETE FROM tasks WHERE id = ?`
	_, err := db.Exec(query, id)
	return err
}
