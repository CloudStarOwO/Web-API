package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"varxs-api/internal/config"
	"varxs-api/internal/database"
	"varxs-api/internal/handlers"
	"varxs-api/internal/install"
	"varxs-api/internal/middleware"
)

func main() {
	// 1. 初始化环境变量与配置
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("[FATAL] 加载配置文件失败: %v", err)
	}

	// 2. 检查安装状态并初始化 MySQL 数据库连接池
	isInstalled := install.IsInstalled()
	if isInstalled {
		db, err := database.InitDB(cfg)
		if err != nil {
			log.Printf("[WARN] 系统已安装但连接 MySQL 失败 (请检查数据库运行状态): %v", err)
		} else {
			defer db.Close()
		}
	} else {
		log.Printf("[INSTALL] 提示：系统尚未完成安装初始化，请在浏览器中访问安装向导进行配置: %s/install", cfg.BaseURL)
	}

	// 3. 设置 Gin 运行模式
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.Cors())
	router.Use(middleware.RequestLogger())

	// 4. 文档与健康探针路由
	router.GET("/", handlers.RootRedirect)
	router.GET("/docs", handlers.ServeDocsUI)
	router.GET("/openapi.json", handlers.ServeOpenAPISpec)
	router.GET("/health", handlers.Health)

	// 5. 系统安装向导路由组 (已安装时自动触发安全熔断 404/403)
	router.GET("/install", handlers.ServeInstallPage)
	installGroup := router.Group("/install/api")
	{
		installGroup.GET("/env", handlers.GetInstallEnv)
		installGroup.POST("/test-db", handlers.TestDatabaseHandler)
		installGroup.POST("/run", handlers.PerformInstallHandler)
	}

	// 6. API v1 路由分组
	v1 := router.Group("/api/v1")
	{
		v1.GET("/health", handlers.Health)

		// 受 Varxs Bearer API Key 鉴权保护的核心业务接口
		authed := v1.Group("")
		authed.Use(middleware.RequireApiKey())
		{
			authed.GET("/user/me", handlers.GetMe)
			authed.GET("/keys", handlers.ListApiKeys)
		}
	}

	// 7. 启动 HTTP 服务
	addr := fmt.Sprintf(":%s", cfg.Port)
	srv := &http.Server{
		Addr:           addr,
		Handler:        router,
		ReadTimeout:    15 * time.Second,
		WriteTimeout:   15 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}

	go func() {
		installStatusText := "已锁定 (正常运行模式)"
		if !isInstalled {
			installStatusText = fmt.Sprintf("待初始化 -> 请访问 %s/install", cfg.BaseURL)
		}

		log.Println("\n" +
			"==========================================================\n" +
			"   ⚡ Varxs Open API Gateway is Running\n" +
			fmt.Sprintf("   • API 服务地址  : %s\n", cfg.BaseURL) +
			fmt.Sprintf("   • 交互式文档 UI : %s/docs\n", cfg.BaseURL) +
			fmt.Sprintf("   • 安装向导状态  : %s\n", installStatusText) +
			fmt.Sprintf("   • OpenAPI 规范  : %s/openapi.json\n", cfg.BaseURL) +
			fmt.Sprintf("   • 数据库状态    : %s:%s (%s)\n", cfg.DatabaseHost, cfg.DatabasePort, cfg.DatabaseName) +
			"==========================================================")

		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("[FATAL] 启动 HTTP 服务异常: %v", err)
		}
	}()

	// 8. 优雅停机信号监听
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("[SHUTDOWN] 接收到退出信号，正在优雅关闭服务...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("[FATAL] 强制关闭服务: %v", err)
	}

	log.Println("[SHUTDOWN] 服务已安全关闭。")
}
