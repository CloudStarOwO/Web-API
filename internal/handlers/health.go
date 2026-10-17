package handlers

import (
	"net/http"
	"runtime"
	"time"

	"github.com/gin-gonic/gin"
	"varxs-api/internal/database"
	"varxs-api/internal/models"
)

var startTime = time.Now()

// Health 系统运行状态与数据库探针
func Health(c *gin.Context) {
	dbStatus := "healthy"
	if database.DB == nil {
		dbStatus = "uninitialized"
	} else if err := database.DB.Ping(); err != nil {
		dbStatus = "error: " + err.Error()
	}

	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	uptime := time.Since(startTime).Truncate(time.Second).String()

	c.JSON(http.StatusOK, models.Success(gin.H{
		"status":     "healthy",
		"service":    "varxs-api",
		"uptime":     uptime,
		"goroutines": runtime.NumGoroutine(),
		"database": gin.H{
			"type":   "mysql",
			"status": dbStatus,
		},
		"memory": gin.H{
			"alloc_mb":       m.Alloc / 1024 / 1024,
			"total_alloc_mb": m.TotalAlloc / 1024 / 1024,
			"sys_mb":         m.Sys / 1024 / 1024,
			"num_gc":         m.NumGC,
		},
	}))
}
