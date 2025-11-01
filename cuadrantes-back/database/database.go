package database

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

func initDB() *sql.DB {
	_ = godotenv.Load()
	dsn := os.Getenv("MYSQL_DSN") // e.g. "user:pass@tcp(127.0.0.1:3306)/cuadrantes_db?parseTime=true"
	if dsn == "" {
		log.Fatal("set MYSQL_DSN env var")
	}
	var err error
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}
	if err := db.Ping(); err != nil {
		log.Fatal("cannot connect to mysql:", err)
	}

	return db
}

func ExecuteQuery(query string, args ...interface{}) (sql.Result, error) {
	db := initDB()
	defer db.Close()

	res, err := db.Exec(query, args...)
	if err != nil {
		return nil, err
	}
	return res, nil
}

func Query(query string, args ...interface{}) (*sql.Rows, error) {
	db := initDB()
	defer db.Close()

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	return rows, nil
}

func QueryRow(query string, args ...interface{}) *sql.Row {
	db := initDB()
	defer db.Close()

	row := db.QueryRow(query, args...)
	return row
}
