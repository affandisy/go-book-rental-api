package db

import (
	"fmt"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitPostgresGORM() *gorm.DB {
	host := os.Getenv("PG_HOST")
	port := os.Getenv("PG_PORT")
	user := os.Getenv("PG_USER")
	password := os.Getenv("PG_PASSWORD")
	name := os.Getenv("PG_DBNAME")

	if host == "" || port == "" || user == "" || password == "" || name == "" {
		log.Fatal("Missing environment")
	}

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable", host, user, password, name, port)

	db, err := gorm.Open(postgres.Open(dsn))
	if err != nil {
		log.Fatal("Failed to connect database", err)
	}

	return db
}
