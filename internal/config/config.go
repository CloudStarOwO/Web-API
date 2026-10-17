package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

type Config struct {
	Port         string
	Env          string
	DatabaseHost string
	DatabasePort string
	DatabaseUser string
	DatabasePass string
	DatabaseName string
	BaseURL      string
	FrontendURL  string
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func LoadConfig() (*Config, error) {
	// 尝试加载本地 .env
	_ = godotenv.Load(".env")

	// 若未在当前目录找到，可尝试从相邻的 varxs-main/.env.local 补全缺省配置
	if os.Getenv("DATABASE_PASSWORD") == "" {
		parentEnv := filepath.Join("..", "varxs-main", ".env.local")
		_ = godotenv.Load(parentEnv)
	}

	cfg := &Config{
		Port:         getEnv("PORT", "8080"),
		Env:          getEnv("ENV", "production"),
		DatabaseHost: getEnv("DATABASE_HOST", "127.0.0.1"),
		DatabasePort: getEnv("DATABASE_PORT", "3306"),
		DatabaseUser: getEnv("DATABASE_USER", "root"),
		DatabasePass: getEnv("DATABASE_PASSWORD", ""),
		DatabaseName: getEnv("DATABASE_NAME", "varxs"),
		BaseURL:      getEnv("BASE_URL", "https://api.varxs.com"),
		FrontendURL:  getEnv("FRONTEND_URL", "https://varxs.com"),
	}

	return cfg, nil
}

// DSN 生成 MySQL 连接字符串
func (c *Config) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		c.DatabaseUser,
		c.DatabasePass,
		c.DatabaseHost,
		c.DatabasePort,
		c.DatabaseName,
	)
}
