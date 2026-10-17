package install

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
	"varxs-api/internal/config"
	"varxs-api/internal/database"
)

type InstallRequest struct {
	DatabaseHost string `json:"databaseHost"`
	DatabasePort string `json:"databasePort"`
	DatabaseUser string `json:"databaseUser"`
	DatabasePass string `json:"databasePass"`
	DatabaseName string `json:"databaseName"`
	Port         string `json:"port"`
	BaseURL      string `json:"baseUrl"`
	FrontendURL  string `json:"frontendUrl"`
}

type InstallResponse struct {
	Success      bool   `json:"success"`
	Message      string `json:"message"`
	DatabaseName string `json:"databaseName"`
	RedirectURL  string `json:"redirectUrl"`
}

// IsInstalled 检查系统是否已初始化并锁定
func IsInstalled() bool {
	if os.Getenv("INSTALLED") == "true" {
		return true
	}

	lockPaths := []string{
		"install.lock",
		filepath.Join(".", "install.lock"),
		".installed",
	}

	for _, p := range lockPaths {
		if _, err := os.Stat(p); err == nil {
			return true
		}
	}

	return false
}

// TestDatabase 测试 MySQL 数据库连通性
func TestDatabase(host, port, user, password, dbName string) (map[string]interface{}, error) {
	if IsInstalled() {
		return nil, fmt.Errorf("系统已完成配置并锁定，禁止重复测试")
	}

	if host == "" {
		host = "127.0.0.1"
	}
	if port == "" {
		port = "3306"
	}
	if user == "" {
		user = "root"
	}
	if dbName == "" {
		dbName = "varxs"
	}

	start := time.Now()
	// 直连目标数据库测试权限与连通性
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&timeout=5s", user, password, host, port, dbName)
	db, err := sqlx.Connect("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("连接数据库 '%s' 失败: %w", dbName, err)
	}
	defer db.Close()

	latency := time.Since(start).Milliseconds()

	var version string
	if err := db.Get(&version, "SELECT VERSION()"); err != nil {
		version = "Unknown"
	}

	// 检查主站是否已建有关键数据表
	var tableCount int
	_ = db.Get(&tableCount, "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = ? AND table_name IN ('users', 'apiKeys')", dbName)

	return map[string]interface{}{
		"connected":    true,
		"version":      version,
		"latencyMs":    latency,
		"targetDB":     dbName,
		"host":         host,
		"port":         port,
		"tableCount":   tableCount,
		"hasUserTable": tableCount > 0,
	}, nil
}

// RunInstallation 保存数据库配置、写入 install.lock 并热重载连接池（不重置/不破坏主站数据）
func RunInstallation(req InstallRequest) (*InstallResponse, error) {
	if IsInstalled() {
		return nil, fmt.Errorf("系统已配置完成并锁定！如需重装请先在服务器上删除 install.lock 文件。")
	}

	// 1. 规整参数默认值
	if req.DatabaseHost == "" {
		req.DatabaseHost = "127.0.0.1"
	}
	if req.DatabasePort == "" {
		req.DatabasePort = "3306"
	}
	if req.DatabaseUser == "" {
		req.DatabaseUser = "root"
	}
	if req.DatabaseName == "" {
		req.DatabaseName = "varxs"
	}
	if req.Port == "" {
		req.Port = "8080"
	}
	if req.BaseURL == "" {
		req.BaseURL = "http://localhost:" + req.Port
	}
	if req.FrontendURL == "" {
		req.FrontendURL = "http://localhost:3000"
	}

	// 2. 校验与目标已有主站数据库的连接
	testDSN := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&timeout=5s",
		req.DatabaseUser, req.DatabasePass, req.DatabaseHost, req.DatabasePort, req.DatabaseName)
	testDB, err := sqlx.Connect("mysql", testDSN)
	if err != nil {
		return nil, fmt.Errorf("无法连接到已有数据库 '%s'，请检查密码是否正确: %w", req.DatabaseName, err)
	}
	_ = testDB.Close()

	// 3. 保存配置至 .env
	newCfg := &config.Config{
		Port:         req.Port,
		Env:          "production",
		DatabaseHost: req.DatabaseHost,
		DatabasePort: req.DatabasePort,
		DatabaseUser: req.DatabaseUser,
		DatabasePass: req.DatabasePass,
		DatabaseName: req.DatabaseName,
		BaseURL:      req.BaseURL,
		FrontendURL:  req.FrontendURL,
	}

	if err := newCfg.SaveToFile(".env"); err != nil {
		return nil, fmt.Errorf("写入 .env 配置文件失败: %w", err)
	}

	// 同步写内存环境变量
	os.Setenv("PORT", req.Port)
	os.Setenv("ENV", "production")
	os.Setenv("DATABASE_HOST", req.DatabaseHost)
	os.Setenv("DATABASE_PORT", req.DatabasePort)
	os.Setenv("DATABASE_USER", req.DatabaseUser)
	os.Setenv("DATABASE_PASSWORD", req.DatabasePass)
	os.Setenv("DATABASE_NAME", req.DatabaseName)
	os.Setenv("BASE_URL", req.BaseURL)
	os.Setenv("FRONTEND_URL", req.FrontendURL)
	os.Setenv("INSTALLED", "true")

	// 4. 写入 install.lock 锁定文件
	lockData := map[string]interface{}{
		"installedAt": time.Now().Format(time.RFC3339),
		"version":     "1.0.0",
		"database":    req.DatabaseName,
		"host":        req.DatabaseHost,
		"port":        req.DatabasePort,
	}
	lockBytes, _ := json.MarshalIndent(lockData, "", "  ")
	_ = os.WriteFile("install.lock", lockBytes, 0644)

	// 5. 热重载全局数据库连接池，零重启即时生效
	if _, err := database.ReloadDB(newCfg); err != nil {
		return nil, fmt.Errorf("配置已保存，但重载数据库连接池失败: %w", err)
	}

	return &InstallResponse{
		Success:      true,
		Message:      "数据库连接已成功挂接！API 服务已就绪，配置向导已永久锁定。",
		DatabaseName: req.DatabaseName,
		RedirectURL:  "/docs",
	}, nil
}
