package models

import (
	"database/sql"
	"time"
)

// 账户分类角色常量 (7 级身份架构)
const (
	RoleSuperAdmin     = "super_admin"     // 超级管理员 (最高权限与全局系统设置)
	RoleAdmin          = "admin"           // 管理员 (平台管理、用户与角色维护)
	RoleDeveloper      = "developer"       // 开发者 (开放平台 API 调用与沙箱调试)
	RoleSupportManager = "support_manager" // 客服经理 (查看用户档案、客诉处置与解封)
	RoleSupport        = "support"         // 客服 (日常支持、状态核查与协助重置)
	RoleUser           = "user"            // 用户 (默认常规注册登录用户)
	RoleGuest          = "guest"           // 游客 (临时访问或受限身份)
)

// User 数据库用户模型 (对应 users 表)
type User struct {
	ID            string         `db:"id" json:"id"`
	Name          sql.NullString `db:"name" json:"name"`
	Email         string         `db:"email" json:"email"`
	EmailVerified *time.Time     `db:"emailVerified" json:"emailVerified"`
	Image         sql.NullString `db:"image" json:"image"`
	Role          string         `db:"role" json:"role"`
	Banned        bool           `db:"banned" json:"banned"`
	BanReason     sql.NullString `db:"ban_reason" json:"banReason"`
	BanExpires    *time.Time     `db:"ban_expires" json:"banExpires"`
	CreatedAt     time.Time      `db:"created_at" json:"createdAt"`
	UpdatedAt     time.Time      `db:"updated_at" json:"updatedAt"`
}

// UserDTO 面向 API 消费者的对外安全脱敏实体
type UserDTO struct {
	ID            string     `json:"id"`
	Name          string     `json:"name"`
	Email         string     `json:"email"`
	EmailVerified *time.Time `json:"emailVerified"`
	Image         string     `json:"image"`
	Role          string     `json:"role"`
	CreatedAt     time.Time  `json:"createdAt"`
}

func (u *User) ToDTO() UserDTO {
	return UserDTO{
		ID:            u.ID,
		Name:          u.Name.String,
		Email:         u.Email,
		EmailVerified: u.EmailVerified,
		Image:         u.Image.String,
		Role:          u.Role,
		CreatedAt:     u.CreatedAt,
	}
}

// ApiKey 数据库 API Key 模型 (对应 apiKeys 表)
type ApiKey struct {
	ID         string     `db:"id" json:"id"`
	UserID     string     `db:"userId" json:"userId"`
	Name       string     `db:"name" json:"name"`
	KeyHash    string     `db:"key_hash" json:"-"`
	KeyPrefix  string     `db:"key_prefix" json:"keyPrefix"`
	LastUsedAt *time.Time `db:"last_used_at" json:"lastUsedAt"`
	CreatedAt  time.Time  `db:"created_at" json:"createdAt"`
}

// ApiKeyDTO 对外只暴露前缀，安全不可逆
type ApiKeyDTO struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	KeyPrefix  string     `json:"keyPrefix"`
	LastUsedAt *time.Time `json:"lastUsedAt"`
	CreatedAt  time.Time  `json:"createdAt"`
}

func (k *ApiKey) ToDTO() ApiKeyDTO {
	return ApiKeyDTO{
		ID:         k.ID,
		Name:       k.Name,
		KeyPrefix:  k.KeyPrefix,
		LastUsedAt: k.LastUsedAt,
		CreatedAt:  k.CreatedAt,
	}
}

// StandardResponse 全站统一 JSON API 响应标准
type StandardResponse struct {
	Code      int         `json:"code"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data,omitempty"`
	Timestamp int64       `json:"timestamp"`
}

func Success(data interface{}, msg ...string) StandardResponse {
	m := "success"
	if len(msg) > 0 && msg[0] != "" {
		m = msg[0]
	}
	return StandardResponse{
		Code:      200,
		Message:   m,
		Data:      data,
		Timestamp: time.Now().Unix(),
	}
}

func Fail(code int, msg string) StandardResponse {
	return StandardResponse{
		Code:      code,
		Message:   msg,
		Timestamp: time.Now().Unix(),
	}
}
