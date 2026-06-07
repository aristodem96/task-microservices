package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

func connectDB() (*sql.DB, error) {
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?parseTime=true&charset=utf8mb4&collation=utf8mb4_unicode_ci",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
	)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("Failed to connect to database: %w", err)
	}

	for i := 1; i <= 10; i++ {
		err = db.Ping()
		if err == nil {
			log.Println("Successfully connected to the database.")
			return db, nil
		}
		log.Printf("Attempt %d: Failed to connect to database: %v", i, err)
		time.Sleep(2 * time.Second)
	}

	return nil, fmt.Errorf("Failed to connect to database after multiple attempts: %w", err)
}
