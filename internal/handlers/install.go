package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"varxs-api/internal/install"
	"varxs-api/internal/models"
)

// ServeInstallPage 渲染数据库配置界面 (若已锁定则返回 404)
func ServeInstallPage(c *gin.Context) {
	if install.IsInstalled() {
		c.String(http.StatusNotFound, "404 Not Found: 系统已完成数据库配置并锁定。如需重新配置请先删除服务器上的 install.lock 文件。")
		return
	}

	c.Header("Content-Type", "text/html; charset=utf-8")
	c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
	c.String(http.StatusOK, install.InstallHTML)
}

type TestDBPayload struct {
	DatabaseHost string `json:"databaseHost"`
	DatabasePort string `json:"databasePort"`
	DatabaseUser string `json:"databaseUser"`
	DatabasePass string `json:"databasePass"`
	DatabaseName string `json:"databaseName"`
}

// TestDatabaseHandler 测试 MySQL 数据库连通性
func TestDatabaseHandler(c *gin.Context) {
	if install.IsInstalled() {
		c.JSON(http.StatusForbidden, models.Fail(403, "系统已完成配置并锁定"))
		return
	}

	var req TestDBPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.Fail(400, "参数解析失败: "+err.Error()))
		return
	}

	data, err := install.TestDatabase(req.DatabaseHost, req.DatabasePort, req.DatabaseUser, req.DatabasePass, req.DatabaseName)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.Fail(400, err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.Success(data, "数据库连接成功"))
}

// PerformInstallHandler 保存数据库配置、锁定并热重载
func PerformInstallHandler(c *gin.Context) {
	if install.IsInstalled() {
		c.JSON(http.StatusForbidden, models.Fail(403, "系统已完成配置并锁定，严禁重复提交"))
		return
	}

	var req install.InstallRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.Fail(400, "请求参数解析失败: "+err.Error()))
		return
	}

	resp, err := install.RunInstallation(req)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.Fail(400, err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.Success(resp, resp.Message))
}
