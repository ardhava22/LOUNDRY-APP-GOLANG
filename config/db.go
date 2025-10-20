package config

import (
	"database/sql"
	"log"

	_ "github.com/jackc/pgx/v5/stdlib"
)

var DB *sql.DB

func ConnectDB() {
	var err error

	dsn := "postgres://postgres:220805@localhost:5432/laundry_db?sslmode=disable"

	DB, err = sql.Open("pgx", dsn)
	if err != nil {
		log.Fatal("Gagal konek ke database:", err)
	}

	if err = DB.Ping(); err != nil {
		log.Fatal("Database tidak merespons:", err)
	}

	log.Println("Database terhubung!")
}
