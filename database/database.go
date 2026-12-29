package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func Connect() error {
    host := os.Getenv("DB_HOST")
	port := os.Getenv("PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")

	if host == "" ||
	   port == "" || user == "" ||
	   password == "" ||
	   dbName == "" {
		return fmt.Errorf("missing required database environment variables")
	   }

	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?parseTime=true",
		user,
		password,
		host,
		port,
		dbName,
	)

	
	var err error

	DB, err = sql.Open("mysql", dsn)

	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}

	if err = DB.Ping(); err != nil {
		DB.Close()
		return fmt.Errorf("MYSQL connection failed: %w", err)
	}

	query := `
	CREATE TABLE IF NOT EXISTS employees (
	
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL,
	email TEXT UNIQUE NOT NULL,
	department TEXT NOT NULL,
	salary REAL NOT NULL
	
	);	
	`

	_, err = DB.Exec(query)

	if err != nil {
		log.Fatal("Table creation failed: ",err)

	}

	log.Println("Database connected successfully!..")
	log.Println("Employees table ready!")

	

	return nil
}