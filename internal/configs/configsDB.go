package configs

import "os"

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
