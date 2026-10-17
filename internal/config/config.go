package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port         string `json:"port"`
	Env          string `json:"env"`
	DatabaseHost string `json:"databaseHost"`
	DatabasePort string `json:"databasePort"`
	DatabaseUser string `json:"databaseUser"`
	DatabasePass string `json:"databasePass"`
	DatabaseName string `json:"databaseName"`
	BaseURL      string `json:"baseUrl"`
	FrontendURL  string `json:"frontendUrl"`
	AuthSecret   string `json:"authSecret"`
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

// LoadConfig 从当前目录 .env 文件或系统环境变量中加载配置
func LoadConfig() (*Config, error) {
	// 尝试加载本地 .env（若不存在则忽略错误）
	_ = godotenv.Load(".env")

	// 若未在当前目录找到，可尝试从相邻的 varxs-main/.env.local 补全缺省配置（便于本地联调）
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
		AuthSecret:   getEnv("AUTH_SECRET", ""),
	}

	return cfg, nil
}

// DSN 生成标准 MySQL 连接字符串 (包含 utf8mb4 与时间解析)
func (c *Config) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true",
		c.DatabaseUser,
		c.DatabasePass,
		c.DatabaseHost,
		c.DatabasePort,
		c.DatabaseName,
	)
}

// ServerDSN 生成未指定数据库的连接字符串 (用于建库操作)
func (c *Config) ServerDSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true",
		c.DatabaseUser,
		c.DatabasePass,
		c.DatabaseHost,
		c.DatabasePort,
	)
}

// SaveToFile 将配置持久化写入 .env 文件
func (c *Config) SaveToFile(filePath string) error {
	content := fmt.Sprintf(`# ========================================================
# Varxs API 生产环境配置（由 Web 安装向导自动生成）
# ========================================================

PORT=%s
ENV=%s
BASE_URL=%s
FRONTEND_URL=%s

# MySQL 数据库配置
DATABASE_HOST=%s
DATABASE_PORT=%s
DATABASE_USER=%s
DATABASE_PASSWORD=%s
DATABASE_NAME=%s

# 认证秘钥
AUTH_SECRET=%s

# 系统已安装标识
INSTALLED=true
`,
		strings.TrimSpace(c.Port),
		strings.TrimSpace(c.Env),
		strings.TrimSpace(c.BaseURL),
		strings.TrimSpace(c.FrontendURL),
		strings.TrimSpace(c.DatabaseHost),
		strings.TrimSpace(c.DatabasePort),
		strings.TrimSpace(c.DatabaseUser),
		strings.TrimSpace(c.DatabasePass),
		strings.TrimSpace(c.DatabaseName),
		strings.TrimSpace(c.AuthSecret),
	)

	return os.WriteFile(filePath, []byte(content), 0644)
}
