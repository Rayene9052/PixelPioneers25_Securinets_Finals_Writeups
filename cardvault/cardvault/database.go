package main

import (
	"database/sql"
	"os"

	_ "github.com/mattn/go-sqlite3"
)

func openDB() (*sql.DB, error) {
	dbPath := os.Getenv("DATABASE_PATH")
	if dbPath == "" {
		dbPath = "./data.db"
	}
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)

	statements := []string{
		`CREATE TABLE IF NOT EXISTS users (
			username TEXT PRIMARY KEY,
			password TEXT NOT NULL,
			bankroll INTEGER NOT NULL DEFAULT 1000
		)`,
		`CREATE TABLE IF NOT EXISTS collection (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			username TEXT NOT NULL,
			listing_id TEXT NOT NULL,
			is_preview INTEGER
		)`,
		`CREATE INDEX IF NOT EXISTS collection_user_idx ON collection(username, id)`,
	}
	for _, statement := range statements {
		if _, err := db.Exec(statement); err != nil {
			db.Close()
			return nil, err
		}
	}
	return db, nil
}
