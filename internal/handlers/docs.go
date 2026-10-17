package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"varxs-api/internal/docs"
	"varxs-api/internal/install"
)

// ServeOpenAPISpec 输出 OpenAPI 3.1 规范的 JSON
func ServeOpenAPISpec(c *gin.Context) {
	c.Header("Content-Type", "application/json; charset=utf-8")
	c.Header("Cache-Control", "no-cache")
	c.String(http.StatusOK, docs.OpenAPISpecJSON)
}

// ServeDocsUI 渲染极简现代风 Varxs 原生交互式 API 文档页面
func ServeDocsUI(c *gin.Context) {
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.String(http.StatusOK, docs.DocsHTMLTemplate)
}

// RootRedirect 根路径便捷重定向：若未安装则引导至 /install，已安装则导向 /docs
func RootRedirect(c *gin.Context) {
	if !install.IsInstalled() {
		c.Redirect(http.StatusTemporaryRedirect, "/install")
		return
	}
	c.Redirect(http.StatusTemporaryRedirect, "/docs")
}
