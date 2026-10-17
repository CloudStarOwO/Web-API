package middleware

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"varxs-api/internal/database"
	"varxs-api/internal/models"
)

// RequireApiKey 校验请求头中的 Varxs Bearer API Key
func RequireApiKey() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			c.JSON(http.StatusUnauthorized, models.Fail(401, "缺少或非法的 Authorization 请求头，格式应为: Bearer <YOUR_API_KEY>"))
			c.Abort()
			return
		}

		rawToken := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
		if !strings.HasPrefix(rawToken, "varxs_key_") && !strings.HasPrefix(rawToken, "vx_live_") {
			c.JSON(http.StatusUnauthorized, models.Fail(401, "非法的 API Key 前缀，Varxs 密钥格式须以 varxs_key_ 开头"))
			c.Abort()
			return
		}

		// 计算 SHA-256 哈希
		hasher := sha256.New()
		hasher.Write([]byte(rawToken))
		keyHash := hex.EncodeToString(hasher.Sum(nil))

		// 查询 apiKeys 表
		var key models.ApiKey
		err := database.DB.Get(&key, "SELECT id, userId, name, key_hash, key_prefix, last_used_at, created_at FROM apiKeys WHERE key_hash = ? LIMIT 1", keyHash)
		if err != nil {
			c.JSON(http.StatusUnauthorized, models.Fail(401, "API Key 无效或已被吊销"))
			c.Abort()
			return
		}

		// 查询关联的 user
		var user models.User
		err = database.DB.Get(&user, "SELECT id, name, email, emailVerified, image, role, banned, ban_reason, ban_expires, created_at, updated_at FROM users WHERE id = ? LIMIT 1", key.UserID)
		if err != nil {
			c.JSON(http.StatusUnauthorized, models.Fail(401, "关联的用户账号不存在"))
			c.Abort()
			return
		}

		// 检查用户是否被封禁（包含时长与到期自动解封逻辑）
		if user.Banned {
			now := time.Now()
			if user.BanExpires != nil && user.BanExpires.Before(now) {
				// 到期自动解除封禁
				go func(uid string) {
					_, _ = database.DB.Exec("UPDATE users SET banned = 0, ban_reason = NULL, ban_expires = NULL WHERE id = ?", uid)
				}(user.ID)
			} else {
				reason := "违反社区规范与服务条款"
				if user.BanReason.Valid && user.BanReason.String != "" {
					reason = user.BanReason.String
				}
				c.JSON(http.StatusForbidden, models.Fail(403, "账号已被管理员封禁，无法调用 API。原因："+reason))
				c.Abort()
				return
			}
		}

		// 异步更新最后活跃时间，不阻塞请求
		go func(keyID string) {
			now := time.Now()
			_, _ = database.DB.Exec("UPDATE apiKeys SET last_used_at = ? WHERE id = ?", now, keyID)
		}(key.ID)

		// 注入 Gin 请求上下文
		c.Set("currentUser", user.ToDTO())
		c.Set("currentKey", key.ToDTO())
		c.Set("userID", user.ID)

		c.Next()
	}
}
