package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"varxs-api/internal/database"
	"varxs-api/internal/models"
)

// GetMe 获取当前 API Key 所绑定的用户脱敏档案
func GetMe(c *gin.Context) {
	val, exists := c.Get("currentUser")
	if !exists {
		c.JSON(http.StatusUnauthorized, models.Fail(401, "未通过 API Key 鉴权"))
		return
	}

	user, ok := val.(models.UserDTO)
	if !ok {
		c.JSON(http.StatusInternalServerError, models.Fail(500, "用户上下文解析异常"))
		return
	}

	c.JSON(http.StatusOK, models.Success(user, "获取当前认证用户信息成功"))
}

// ListApiKeys 获取当前用户的全部开放平台 API Key 列表 (仅显示脱敏前缀)
func ListApiKeys(c *gin.Context) {
	userIDVal, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, models.Fail(401, "未通过身份验证"))
		return
	}
	userID := userIDVal.(string)

	db := database.GetDB()
	if db == nil {
		c.JSON(http.StatusServiceUnavailable, models.Fail(503, "数据库连接不可用"))
		return
	}

	var rawKeys []models.ApiKey
	err := db.Select(&rawKeys, "SELECT id, userId, name, key_prefix, last_used_at, created_at FROM apiKeys WHERE userId = ? ORDER BY created_at DESC", userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.Fail(500, "查询 API Key 列表失败: "+err.Error()))
		return
	}

	dtos := make([]models.ApiKeyDTO, 0, len(rawKeys))
	for _, k := range rawKeys {
		dtos = append(dtos, k.ToDTO())
	}

	c.JSON(http.StatusOK, models.Success(dtos, "获取密钥列表成功"))
}
