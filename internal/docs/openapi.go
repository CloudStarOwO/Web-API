package docs

// OpenAPISpecJSON 提供 OpenAPI 3.1.0 标准 JSON 描述
const OpenAPISpecJSON = `{
  "openapi": "3.1.0",
  "info": {
    "title": "Varxs Open Platform API",
    "version": "1.0.0",
    "description": "Varxs 开放平台高性能开发者接口体系。提供微秒级 API Key 鉴权、用户与通行密钥数据联动、健康探针与开放平台公共指标服务。\n\n### 鉴权说明\n所有受保护接口均需在 HTTP Header 中附带您的 API Key：\nAuthorization: Bearer varxs_key_...\n\n您可前往 Varxs 个人中心 (https://varxs.com/profile) 一键创建与管理您的 API Key。",
    "contact": {
      "name": "Varxs 开发者支持",
      "url": "https://varxs.com"
    }
  },
  "servers": [
    {
      "url": "https://api.varxs.com",
      "description": "Varxs API 生产服务端"
    },
    {
      "url": "https://varxs.com",
      "description": "Varxs 官方站点"
    },
    {
      "url": "https://www.varxs.com",
      "description": "Varxs 官方镜像站点"
    }
  ],
  "security": [
    {
      "BearerAuth": []
    }
  ],
  "components": {
    "securitySchemes": {
      "BearerAuth": {
        "type": "http",
        "scheme": "bearer",
        "bearerFormat": "Varxs API Key (varxs_key_...)",
        "description": "输入以 varxs_key_ 开头的 Varxs 开放密钥"
      }
    },
    "schemas": {
      "StandardResponse": {
        "type": "object",
        "properties": {
          "code": { "type": "integer", "example": 200 },
          "message": { "type": "string", "example": "success" },
          "data": { "type": "object" },
          "timestamp": { "type": "integer", "example": 1776081600 }
        }
      },
      "UserDTO": {
        "type": "object",
        "properties": {
          "id": { "type": "string", "example": "cly1234567890" },
          "name": { "type": "string", "example": "CloudStar" },
          "email": { "type": "string", "example": "cloudstarx@outlook.com" },
          "emailVerified": { "type": "string", "format": "date-time", "nullable": true },
          "image": { "type": "string", "example": "https://static.varxs.com/img/dark_icon.webp" },
          "role": { "type": "string", "example": "developer", "enum": ["super_admin", "admin", "developer", "support_manager", "support", "user", "guest"], "description": "账户权限等级：超级管理员(super_admin)、管理员(admin)、开发者(developer)、客服经理(support_manager)、客服(support)、普通用户(user)、游客(guest)" },
          "createdAt": { "type": "string", "format": "date-time" }
        }
      },
      "ApiKeyDTO": {
        "type": "object",
        "properties": {
          "id": { "type": "string", "example": "key_018fbc..." },
          "name": { "type": "string", "example": "生产环境服务密钥" },
          "keyPrefix": { "type": "string", "example": "varxs_key_4f8a..." },
          "lastUsedAt": { "type": "string", "format": "date-time", "nullable": true },
          "createdAt": { "type": "string", "format": "date-time" }
        }
      },
      "ServiceItem": {
        "type": "object",
        "properties": {
          "id": { "type": "string", "example": "auth-passkey" },
          "name": { "type": "string", "example": "Passkey 生物认证套件" },
          "description": { "type": "string" },
          "category": { "type": "string", "example": "Identity & Security" },
          "status": { "type": "string", "example": "active" },
          "features": {
            "type": "array",
            "items": { "type": "string" }
          }
        }
      }
    }
  },
  "paths": {
    "/health": {
      "get": {
        "summary": "系统健康探针与运行时指标",
        "description": "监控 API 服务健康状态、协程并发数、系统内存占用及 MySQL 数据库连通性。",
        "tags": ["System"],
        "security": [],
        "responses": {
          "200": {
            "description": "服务运行健康",
            "content": {
              "application/json": {
                "schema": { "$ref": "#/components/schemas/StandardResponse" }
              }
            }
          }
        }
      }
    }
  }
}`
