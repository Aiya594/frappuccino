package storage

import (
	"database/sql"
	"fmt"
	"time"

	config "frappuccino/internal/configs"

	_ "github.com/lib/pq"
)

func ConnectDB(cfg *config.ConfigsDB) (*sql.DB, error) {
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
