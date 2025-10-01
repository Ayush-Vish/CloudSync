package db

import (
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type PostgresConfig struct {
	DSN string
}

func Connect(cfg PostgresConfig) *gorm.DB {
	db, err := gorm.Open(postgres.Open(cfg.DSN), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to Neon Postgres: %v", err)
	}
	log.Println("Connected to Neon Postgres successfully")
	return db
}
