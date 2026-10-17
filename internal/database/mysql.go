package database

import (
	"fmt"
	"log"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
	"varxs-api/internal/config"
)

var DB *sqlx.DB

func InitDB(cfg *config.Config) (*sqlx.DB, error) {
	dsn := cfg.DSN()
	db, err := sqlx.Connect("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MySQL database: %w", err)
	}

	// 优化连接池参数
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetConnMaxIdleTime(3 * time.Minute)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping MySQL database: %w", err)
	}

	log.Printf("[DB] Successfully connected to MySQL database '%s' at %s:%s",
		cfg.DatabaseName, cfg.DatabaseHost, cfg.DatabasePort)

	DB = db
	return db, nil
}
