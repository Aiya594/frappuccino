package main

import (
	"database/sql"
	"fmt"
	"hot-coffee/internal/configs"
	"log"

	_ "github.com/lib/pq"
)

func main() {

	dbConfig := configs.NewConfigsDB()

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
