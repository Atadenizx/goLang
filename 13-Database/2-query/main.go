package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	"golang.org/x/crypto/bcrypt"

	_ "github.com/mattn/go-sqlite3"
)

var profilesSchema = `
	CREATE TABLE IF NOT EXISTS profiles (
	user_id INTEGER PRIMARY KEY REFERENCES users(user_id) ON DELETE CASCADE,
	avatar TEXT NOT NULL,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);
`

var usersSchema = `
    CREATE TABLE IF NOT EXISTS users (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        name TEXT NOT NULL,
        email TEXT NOT NULL UNIQUE,
        hashed_password BLOB NOT NULL,
        created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
    );
`

type User struct {
	ID             int       `json:"id"`
	Name           string    `json:"name"`
	Email          string    `json:"email"`
	HashedPassword string    `json:"-"`
	CreatedAt      time.Time `json:"created_at"`
	Profile        Profile   `json:"profile"`
}

type Profile struct {
	UserID    int       `json:"user_id"`
	Avatar    string    `json:"avatar"`
	CreatedAt time.Time `json:"created_at"`
}

func main() {
	dbName := "usersDatabase.db"

	db, err := sql.Open("sqlite3", dbName)
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		fmt.Println("Closing db...")
		if err := db.Close(); err != nil {
			log.Printf("Error closing db connection: %v", err)
		}
	}()

	err = db.Ping()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("DB connection established")
	// err = createTables(db, usersSchema, profilesSchema)
	// if err != nil {
	// 	log.Fatal(err)
	// }

	// fmt.Println("Table has created")
	// user, err := getUserByEmail(db, "jhon1@email.com")

	// users, err := getAllUsers(db)
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// // bs = byteslice
	// bs, err := json.MarshalIndent(users, "", "")
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// fmt.Println(string(bs))

	userId, err := createUserWithTx(db, "ata", "ata@emial.com", "ata123", "atavatar")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("USER ID:", userId)
}

func createTable(db *sql.DB, schema string) error {
	_, err := db.Exec(schema)
	if err != nil {
		return err
	}
	return nil
}

func createTables(db *sql.DB, schemas ...string) error {
	for _, schema := range schemas {
		_, err := db.Exec(schema)
		if err != nil {
			return err
		}
	}
	return nil
}

func createUserWithTx(db *sql.DB, name, email, password, avatar string) (int64, error) {
	ctx := context.Background()

	tx, err := db.BeginTx(ctx, nil)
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

func createUserWithPreparedStatement(db *sql.DB, name, email, password string) (int64, error) {
	statement, err := db.Prepare(`INSERT INTO users (name, email, hashed_password) VALUES (?, ?, ?)`)
	if err != nil {
		return 0, err
	}
	defer statement.Close()

	hashedPasswordByteSlice, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return 0, err
	}

	hashedPassword := string(hashedPasswordByteSlice)

	res, err := statement.Exec(name, email, hashedPassword)
	if err != nil {
		log.Fatal(err)
	}
	return res.LastInsertId()
}

func createUser(db *sql.DB, name, email, password string) (int64, error) {
	statement := `INSERT INTO users (name, email, hashed_password) VALUES (?, ?, ?)`

	hashedPasswordByteSlice, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return 0, err
	}

	hashedPassword := string(hashedPasswordByteSlice)

	res, err := db.Exec(statement, name, email, hashedPassword)
	if err != nil {
		log.Fatal(err)
	}
	return res.LastInsertId()
}

func getUserByEmail(db *sql.DB, email string) (*User, error) {
	statement := `SELECT id, name, email, hashed_password, created_at FROM users WHERE email = ?`

	row := db.QueryRow(statement, email)
	var user User
	err := row.Scan(&user.ID, &user.Name, &user.Email, &user.HashedPassword, &user.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("user not found")
		}
		return nil, err
	}

	return &user, nil
}

func getAllUsers(db *sql.DB) ([]User, error) {
	stmt := `SELECT id, name, email, hashed_password, created_at FROM users`
	rows, err := db.Query(stmt)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User

	for rows.Next() {
		var user User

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
