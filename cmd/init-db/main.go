package main

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// Load .env file
	godotenv.Load()

	// Connection string to postgres default database
	host := os.Getenv("DB_HOST")
	if host == "" {
		host = "localhost"
	}
	port := os.Getenv("DB_PORT")
	if port == "" {
		port = "5432"
	}
	user := os.Getenv("DB_USER")
	if user == "" {
		user = "postgres"
	}
	password := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")
	if dbName == "" {
		dbName = "argho"
	}

	// Connect to postgres database to create new database
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=postgres sslmode=disable",
		host, port, user, password)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to postgres: %v", err)
	}

	// Create database if it doesn't exist
	result := db.Exec(fmt.Sprintf("CREATE DATABASE %s", dbName))
	if result.Error != nil {
		log.Printf("Database might already exist: %v", result.Error)
	} else {
		log.Printf("Created database: %s", dbName)
	}

	// Now connect to the new database and run migrations
	dsn = fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbName)

	db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to %s database: %v", dbName, err)
	}

	log.Printf("Successfully connected to database: %s", dbName)
	log.Println("Database is ready!")
}
