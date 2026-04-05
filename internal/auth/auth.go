package auth

import (
	"database/sql"
	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID    int64  `json:"id"`
	Login string `json:"login"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

func RegisterUser(db *sql.DB, login, password, name, email, role string) (int64, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return 0, err
	}

	query := `INSERT INTO users (login, password_hash, name, email, role) VALUES (?, ?, ?, ?, ?)`
	result, err := db.Exec(query, login, string(hash), name, email, role)
	if err != nil {
		return 0, err
	}

	return result.LastInsertId()
}

func LoginUser(db *sql.DB, login, password string) (*User, error) {
	query := `SELECT id, login, password_hash, name, email, role FROM users WHERE login = ?`
	row := db.QueryRow(query, login)

	var u User
	var hash string

	err := row.Scan(&u.ID, &u.Login, &hash, &u.Name, &u.Email, &u.Role)
	if err != nil {
		return nil, err
	}

	err = bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	if err != nil {
		return nil, err
	}

	return &u, nil
}
