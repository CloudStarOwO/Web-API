package database

import (
	_ "embed"
	"fmt"
	"log"
	"sync"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
	"varxs-api/internal/config"
)

//go:embed schema.sql
var SchemaSQL string

var (
	DB   *sqlx.DB
	lock sync.RWMutex
)

// InitDB 初始化数据库连接池
func InitDB(cfg *config.Config) (*sqlx.DB, error) {
	lock.Lock()
	defer lock.Unlock()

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
		_ = db.Close()
		return nil, fmt.Errorf("failed to ping MySQL database: %w", err)
	}

	log.Printf("[DB] Successfully connected to MySQL database '%s' at %s:%s",
		cfg.DatabaseName, cfg.DatabaseHost, cfg.DatabasePort)

	// 若已有旧连接，则先安全关闭
	if DB != nil {
		_ = DB.Close()
	}
	DB = db
	return db, nil
}

// ReloadDB 在安装或配置热更新后，安全平滑重载全局连接池
func ReloadDB(cfg *config.Config) (*sqlx.DB, error) {
	return InitDB(cfg)
}

// GetDB 安全获取当前数据库连接
func GetDB() *sqlx.DB {
	lock.RLock()
	defer lock.RUnlock()
	return DB
}

// ExecuteSchema 执行全套表结构初始化
func ExecuteSchema(db *sqlx.DB) error {
	if db == nil {
		return fmt.Errorf("database handle is nil")
	}

	_, err := db.Exec(SchemaSQL)
	if err != nil {
		return fmt.Errorf("failed to execute schema DDL: %w", err)
	}
	return nil
}
