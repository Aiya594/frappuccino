package configs

import (
	"database/sql"
	"fmt"
	"os"
	"time"
)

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

func (cfg *ConfigsDB) ConnectDB() (*sql.DB, error) {
	conn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.DBhost, cfg.DBport, cfg.DBuser, cfg.DBpassword, cfg.DBname,
	)

	db, err := sql.Open("postgres", conn)
	if err != nil {
		return nil, err
	}

	for i := 0; i < 10; i++ {
		if err := db.Ping(); err == nil {
			return db, nil
		}
		time.Sleep(1 * time.Second)
	}

	return nil, fmt.Errorf("failed to connect to DB after retries")
}
