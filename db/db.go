package db

import (
	"database/sql"
	"errors"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)


func InitDB() (*sql.DB, error) {

	errEnv := godotenv.Load()
	if errEnv != nil {
		return nil, errors.New("Error loading .env file")
	}

	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbUser := os.Getenv("DB_USERNAME")
	dbPass := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")
	var err error
	connectionString := dbUser+":"+dbPass+"@tcp("+dbHost+":"+dbPort+")/"+dbName
	db, err := sql.Open("mysql", connectionString)
	if err != nil {
		return nil, errors.New("Error opening database connection: "+err.Error())
	}
	return db , nil
}