package config

import (
	"database/sql"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func ConnectDB() (*sql.DB, error) {
	var err error
	DB, err = sql.Open("mysql", "root:Hasan@2026@tcp(127.0.0.1:3306)/employeedb")

	if err != nil {
		log.Fatal(err)
	}

	err = DB.Ping()
	if err != nil {
		log.Fatal("DB not connected:", err)
	}

	log.Println(" MySQL Connected")
	return DB, nil
}
