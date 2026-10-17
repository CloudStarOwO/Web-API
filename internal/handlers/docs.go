package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"varxs-api/internal/docs"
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

// RootRedirect 根路径便捷重定向至 /docs
func RootRedirect(c *gin.Context) {
	c.Redirect(http.StatusMovedPermanently, "/docs")
}

