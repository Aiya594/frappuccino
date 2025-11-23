package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
)

func main() {

	dbConfig := NewConfigsDB()

	conn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbConfig.DBhost, dbConfig.DBport, dbConfig.DBuser, dbConfig.DBpassword, dbConfig.DBname)

	db, err := sql.Open("postgres", conn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		log.Fatal(err)
	}
}

type ConfigsDB struct {
	DBhost     string
	DBuser     string
	DBpassword string
	DBname     string
	DBport     string
}

func NewConfigsDB() *ConfigsDB {
	dbHost := os.Getenv("DB_HOST")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")
	dbPort := os.Getenv("DB_PORT")

	return &ConfigsDB{
		DBhost:     dbHost,
		DBuser:     dbUser,
		DBpassword: dbPassword,
		DBname:     dbName,
		DBport:     dbPort,
	}
}
