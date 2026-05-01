package database

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"go-starter/internal/config"

	_ "github.com/lib/pq"
)

func NewPostgres(cfg *config.Config) *sql.DB {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.DBHost, cfg.DBPort,
		cfg.DBUser, cfg.DBPassword,
		cfg.DBName, cfg.DBSSLMode,
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal("failed to open DB:", err)
	}

	// connection pool config
	db.SetMaxOpenConns(100)
	db.SetMaxIdleConns(20)
	db.SetConnMaxLifetime(time.Hour)
	db.SetConnMaxIdleTime(10 * time.Minute)

	// verify connection
	if err := db.Ping(); err != nil {
		log.Fatal("failed to ping DB:", err)
	}

	log.Println("✅ PostgreSQL connected")
	return db
}
