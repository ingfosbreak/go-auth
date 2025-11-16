package database

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
    "github.com/ingfosbreak/go-auth/internal/config"
)

func ConnectPostgres(cfg *config.Config) *sql.DB {
	var err error
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.PostgresHost,
		cfg.PostgresPort,
		cfg.PostgresUser,
		cfg.PostgresPass,
		cfg.PostgresDB,
	)

	DB, err := sql.Open("postgres", dsn )
	if err != nil {
		log.Fatal(err)
	}

	if err = DB.Ping(); err != nil {
		log.Fatal("❌ Unable to connect to Postgres:", err)
	}

	fmt.Println("✅ Connected to PostgreSQL")
	return DB
}