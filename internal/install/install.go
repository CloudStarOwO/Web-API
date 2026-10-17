package install

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
	"golang.org/x/crypto/scrypt"
	"varxs-api/internal/config"
	"varxs-api/internal/database"
)

type InstallRequest struct {
	DatabaseHost   string `json:"databaseHost"`
	DatabasePort   string `json:"databasePort"`
	DatabaseUser   string `json:"databaseUser"`
	DatabasePass   string `json:"databasePass"`
	DatabaseName   string `json:"databaseName"`
	Port           string `json:"port"`
	BaseURL        string `json:"baseUrl"`
	FrontendURL    string `json:"frontendUrl"`
	AdminEmail     string `json:"adminEmail"`
	AdminPassword  string `json:"adminPassword"`
	CreateRootKey  bool   `json:"createRootKey"`
}

type InstallResponse struct {
	Success      bool   `json:"success"`
	Message      string `json:"message"`
	RootApiKey   string `json:"rootApiKey,omitempty"`
	DatabaseName string `json:"databaseName"`
	AdminEmail   string `json:"adminEmail,omitempty"`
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

// CheckEnvironment 探测环境自检项
func CheckEnvironment() map[string]interface{} {
	cwd, _ := os.Getwd()

	// 测试当前工作目录写权限
	writePerm := true
	testFile := filepath.Join(cwd, fmt.Sprintf(".write_test_%d.tmp", time.Now().UnixNano()))
	if err := os.WriteFile(testFile, []byte("ok"), 0644); err != nil {
		writePerm = false
	} else {
		_ = os.Remove(testFile)
	}

	return map[string]interface{}{
		"os":          runtime.GOOS,
		"arch":        runtime.GOARCH,
		"goVersion":   runtime.Version(),
		"installed":   IsInstalled(),
		"cwd":         cwd,
		"writable":    writePerm,
		"currentTime": time.Now().Format("2006-01-02 15:04:05"),
	}
}

// TestDatabase 测试 MySQL 连通性与版本
func TestDatabase(host, port, user, password, dbName string) (map[string]interface{}, error) {
	if IsInstalled() {
		return nil, fmt.Errorf("系统已安装完成并锁定，禁止重复测试")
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

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/?charset=utf8mb4&timeout=5s", user, password, host, port)
	db, err := sqlx.Connect("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("连接 MySQL 失败: %w", err)
	}
	defer db.Close()

	var version string
	if err := db.Get(&version, "SELECT VERSION()"); err != nil {
		version = "Unknown"
	}

	// 检查目标数据库是否存在
	dbExists := false
	if dbName != "" {
		var existingName string
		err := db.Get(&existingName, "SHOW DATABASES LIKE ?", dbName)
		if err == nil && existingName != "" {
			dbExists = true
		}
	}

	return map[string]interface{}{
		"connected":    true,
		"version":      version,
		"dbExists":     dbExists,
		"targetDB":     dbName,
		"host":         host,
		"port":         port,
		"user":         user,
	}, nil
}

// hashPasswordScrypt 生成与前端主站完全兼容的 scrypt 哈希
func hashPasswordScrypt(plain string) (string, error) {
	saltBytes := make([]byte, 16)
	if _, err := rand.Read(saltBytes); err != nil {
		return "", err
	}
	salt := hex.EncodeToString(saltBytes)

	derived, err := scrypt.Key([]byte(plain), []byte(salt), 16384, 8, 1, 64)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("$scrypt$16384$8$1$%s$%s", salt, hex.EncodeToString(derived)), nil
}

// RunInstallation 执行全自动一键初始化
func RunInstallation(req InstallRequest) (*InstallResponse, error) {
	if IsInstalled() {
		return nil, fmt.Errorf("系统已完成安装并锁定！如需重装请先在服务器上删除 install.lock 文件。")
	}

	// 1. 参数默认值规整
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

	// 2. 建立临时连接以自动建库
	serverDSN := fmt.Sprintf("%s:%s@tcp(%s:%s)/?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true&timeout=10s",
		req.DatabaseUser, req.DatabasePass, req.DatabaseHost, req.DatabasePort)

	serverDB, err := sqlx.Connect("mysql", serverDSN)
	if err != nil {
		return nil, fmt.Errorf("连接 MySQL 服务器失败: %w", err)
	}

	createDBSQL := fmt.Sprintf("CREATE DATABASE IF NOT EXISTS `%s` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;", req.DatabaseName)
	if _, err := serverDB.Exec(createDBSQL); err != nil {
		_ = serverDB.Close()
		return nil, fmt.Errorf("创建数据库 '%s' 失败: %w", req.DatabaseName, err)
	}
	_ = serverDB.Close()

	// 3. 连接新数据库并执行 Schema 建表
	targetDSN := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true&timeout=15s",
		req.DatabaseUser, req.DatabasePass, req.DatabaseHost, req.DatabasePort, req.DatabaseName)

	targetDB, err := sqlx.Connect("mysql", targetDSN)
	if err != nil {
		return nil, fmt.Errorf("连接已创建的数据库失败: %w", err)
	}
	defer targetDB.Close()

	if err := database.ExecuteSchema(targetDB); err != nil {
		return nil, fmt.Errorf("执行表结构初始化失败: %w", err)
	}

	// 4. 初始化超级管理员（如果填写了邮箱与密码）
	adminUID := "admin_" + fmt.Sprintf("%x", time.Now().UnixNano())
	if req.AdminEmail != "" && req.AdminPassword != "" {
		hashedPwd, err := hashPasswordScrypt(req.AdminPassword)
		if err != nil {
			return nil, fmt.Errorf("加密管理员密码失败: %w", err)
		}

		insertAdminSQL := `
			INSERT INTO users (id, name, email, password, role, emailVerified, created_at, updated_at)
			VALUES (?, '超级管理员', ?, ?, 'super_admin', NOW(3), NOW(3), NOW(3))
			ON DUPLICATE KEY UPDATE
				name = '超级管理员',
				password = VALUES(password),
				role = 'super_admin',
				emailVerified = NOW(3);
		`
		if _, err := targetDB.Exec(insertAdminSQL, adminUID, req.AdminEmail, hashedPwd); err != nil {
			return nil, fmt.Errorf("创建管理员账号失败: %w", err)
		}
	}

	// 5. 生成 32 字节高强度 Auth Secret
	secretBytes := make([]byte, 32)
	_, _ = rand.Read(secretBytes)
	authSecret := hex.EncodeToString(secretBytes)

	// 6. 可选生成初始 Root API Key
	rootKeyPlain := ""
	if req.CreateRootKey || req.AdminEmail != "" {
		keyBytes := make([]byte, 24)
		_, _ = rand.Read(keyBytes)
		rootKeyPlain = "varxs_key_" + hex.EncodeToString(keyBytes)

		keyHasher := sha256.New()
		keyHasher.Write([]byte(rootKeyPlain))
		keyHash := hex.EncodeToString(keyHasher.Sum(nil))

		keyID := "key_" + hex.EncodeToString(keyBytes[:8])
		keyPrefix := rootKeyPlain[:14] + "..."

		insertKeySQL := `
			INSERT INTO apiKeys (id, userId, name, key_prefix, key_hash, created_at)
			VALUES (?, ?, '系统初始化超级开发者密钥', ?, ?, NOW(3));
		`
		_, _ = targetDB.Exec(insertKeySQL, keyID, adminUID, keyPrefix, keyHash)
	}

	// 7. 保存配置至 .env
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
		AuthSecret:   authSecret,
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
	os.Setenv("AUTH_SECRET", authSecret)
	os.Setenv("INSTALLED", "true")

	// 8. 写入 install.lock 锁定文件
	lockData := map[string]interface{}{
		"installedAt":   time.Now().Format(time.RFC3339),
		"version":       "1.0.0",
		"database":      req.DatabaseName,
		"host":          req.DatabaseHost,
		"adminEmail":    req.AdminEmail,
		"createdRootKey": rootKeyPlain != "",
	}
	lockBytes, _ := json.MarshalIndent(lockData, "", "  ")
	_ = os.WriteFile("install.lock", lockBytes, 0644)

	// 9. 热重载全局数据库连接池（实现零重启即时生效）
	_, _ = database.ReloadDB(newCfg)

	return &InstallResponse{
		Success:      true,
		Message:      "Varxs API 服务初始化成功！数据库与数据表已就绪，安装向导已永久锁定。",
		RootApiKey:   rootKeyPlain,
		DatabaseName: req.DatabaseName,
		AdminEmail:   req.AdminEmail,
		RedirectURL:  "/docs",
	}, nil
}
