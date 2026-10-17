package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"varxs-api/internal/install"
	"varxs-api/internal/models"
)

// ServeInstallPage 渲染系统安装向导 UI (若已安装则硬阻断并返回 404)
func ServeInstallPage(c *gin.Context) {
	if install.IsInstalled() {
		c.String(http.StatusNotFound, "404 Not Found: 系统已完成安装并锁定。如需重装请先删除服务器上的 install.lock 文件。")
		return
	}

	c.Header("Content-Type", "text/html; charset=utf-8")
	c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
	c.String(http.StatusOK, install.InstallHTML)
}

// GetInstallEnv 获取当前宿主环境自检指标
func GetInstallEnv(c *gin.Context) {
	if install.IsInstalled() {
		c.JSON(http.StatusForbidden, models.Fail(403, "系统已完成安装，禁止访问安装探针"))
		return
	}

	c.JSON(http.StatusOK, models.Success(install.CheckEnvironment()))
}

type TestDBPayload struct {
	DatabaseHost string `json:"databaseHost"`
	DatabasePort string `json:"databasePort"`
	DatabaseUser string `json:"databaseUser"`
	DatabasePass string `json:"databasePass"`
	DatabaseName string `json:"databaseName"`
}

// TestDatabaseHandler 测试 MySQL 连接与版本
func TestDatabaseHandler(c *gin.Context) {
	if install.IsInstalled() {
		c.JSON(http.StatusForbidden, models.Fail(403, "系统已安装锁定"))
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

	c.JSON(http.StatusOK, models.Success(data, "MySQL 连通性测试通过"))
}

// PerformInstallHandler 执行全自动一键初始化
func PerformInstallHandler(c *gin.Context) {
	if install.IsInstalled() {
		c.JSON(http.StatusForbidden, models.Fail(403, "系统已安装锁定，严禁重复执行"))
		return
	}

	var req install.InstallRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.Fail(400, "安装请求参数解析失败: "+err.Error()))
		return
	}

	resp, err := install.RunInstallation(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.Fail(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.Success(resp, resp.Message))
}
