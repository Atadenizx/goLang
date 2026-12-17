package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"goLang/13-Database/3-repo-pattern/models"

	"golang.org/x/crypto/bcrypt"
)

type UserRepository interface {
	CreateUser(name, email, password, avatar string) (int64, error)
	GetAllUsers() ([]models.User, error)
	GetUserByEmail(email string) (*models.User, error)
}

type SQLUserRepository struct {
	db *sql.DB
}

func NewSQLUserRepository(db *sql.DB) UserRepository {
	return &SQLUserRepository{db: db}
}

func (r *SQLUserRepository) CreateUser(name, email, password, avatar string) (int64, error) {
	ctx := context.Background()

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	statement, err := tx.PrepareContext(ctx, `INSERT INTO users (name, email, hashed_password) VALUES (?, ?, ?)`)
	if err != nil {
		return 0, err
	}
	defer statement.Close()

	hashedPasswordByteSlice, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return 0, err
	}

	res, err := statement.Exec(name, email, hashedPasswordByteSlice)
	if err != nil {
		return 0, err
	}

	userId, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	profileStmt, err := tx.PrepareContext(ctx, `INSERT INTO profiles (user_id, avatar) VALUES(?, ?)`)
	if err != nil {
		return 0, err
	}
	defer profileStmt.Close()

	_, err = profileStmt.Exec(userId, avatar)
	if err != nil {
		return 0, err
	}

	err = tx.Commit()
	if err != nil {
		return 0, err
	}

	return userId, nil
}

func (r *SQLUserRepository) GetAllUsers() ([]models.User, error) {
	stmt := `SELECT id, name, email, hashed_password, created_at FROM users`
	rows, err := r.db.Query(stmt)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User

	for rows.Next() {
		var user models.User

		err := rows.Scan(
			&user.ID,
			&user.Name,
			&user.Email,
			&user.HashedPassword,
			&user.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

func (r *SQLUserRepository) GetUserByEmail(email string) (*models.User, error) {
	statement := `SELECT id, name, email, hashed_password, created_at FROM users WHERE email = ?`

	row := r.db.QueryRow(statement, email)
	var user models.User
	err := row.Scan(&user.ID, &user.Name, &user.Email, &user.HashedPassword, &user.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("user not found")
		}
		return nil, err
	}

	return &user, nil
}
