package main

import (
	"database/sql"
	"fmt"
	"goLang/13-Database/3-repo-pattern/repository"
	"log"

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

func main() {
	dbName := "usersDatabase.db"
	db, err := connectToDb(dbName)
	checkErr(err)
	defer db.Close()

	fmt.Println("Database is connected")

	repo := repository.NewSQLUserRepository(db)

	userID, err := repo.CreateUser("User from repo", "repo@email", "repo123", "repoAvatr")
	checkErr(err)
	fmt.Println(userID)
}

func checkErr(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func connectToDb(name string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", name)
	if err != nil {
		log.Fatal(err)
	}

	err = db.Ping()
	if err != nil {
		return nil, err
	}

	return db, nil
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
