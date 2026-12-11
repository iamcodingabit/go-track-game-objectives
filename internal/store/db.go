package store

import (
	"database/sql"
	"log"

	_ "modernc.org/sqlite"
)


func OpenDB(dbPath string) (*sql.DB, error){
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	log.Println("Database operation successful!")
	return db, nil
}