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
      "url": "http://localhost:8080",
      "description": "本地开发/调试地址"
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
    },
    "/api/v1/health": {
      "get": {
        "summary": "API v1 专用健康探针",
        "description": "同根探针，供负载均衡探活与网关健康检查专用。",
        "tags": ["System"],
        "security": [],
        "responses": {
          "200": {
            "description": "探针就绪"
          }
        }
      }
    },
    "/api/v1/user/me": {
      "get": {
        "summary": "获取当前 API Key 绑定的用户信息",
        "description": "根据请求头传递的 Bearer API Key 验证并返回关联用户的脱敏身份信息。",
        "tags": ["User & Auth"],
        "security": [
          { "BearerAuth": [] }
        ],
        "responses": {
          "200": {
            "description": "成功返回当前用户档案",
            "content": {
              "application/json": {
                "schema": {
                  "allOf": [
                    { "$ref": "#/components/schemas/StandardResponse" },
                    {
                      "properties": {
                        "data": { "$ref": "#/components/schemas/UserDTO" }
                      }
                    }
                  ]
                }
              }
            }
          },
          "401": {
            "description": "API Key 无效、已吊销或未提供 Authorization 头"
          },
          "403": {
            "description": "用户账号处于封禁状态"
          }
        }
      }
    },
    "/api/v1/keys": {
      "get": {
        "summary": "查询当前用户的 API Key 列表",
        "description": "查询当前用户创建的所有 API Key（脱敏显示前缀），并返回最后调用时间与创建时间。",
        "tags": ["User & Auth"],
        "security": [
          { "BearerAuth": [] }
        ],
        "responses": {
          "200": {
            "description": "成功返回密钥列表",
            "content": {
              "application/json": {
                "schema": {
                  "allOf": [
                    { "$ref": "#/components/schemas/StandardResponse" },
                    {
                      "properties": {
                        "data": {
                          "type": "array",
                          "items": { "$ref": "#/components/schemas/ApiKeyDTO" }
                        }
                      }
                    }
                  ]
                }
              }
            }
          },
          "401": {
            "description": "未授权"
          }
        }
      }
    }
  }
}`
