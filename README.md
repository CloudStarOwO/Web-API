# Varxs Open API (Golang)

基于 Go (Golang) + Gin + MySQL 构建的企业级高性能开放平台 API 服务端，具备微秒级 API Key 鉴权、与 Varxs 主站无缝共享用户与通行密钥凭据、以及与官网极简灰白黑风格 100% 对齐的自动化交互式 API 开发者文档。

---

## 🚀 核心特性

- **极致性能**：基于 Gin 高性能轻量路由与 MySQL 连接池，提供毫秒级响应能力。
- **微秒级密钥鉴权**：严格遵循 `Authorization: Bearer varxs_key_...` 标准，SHA-256 安全哈希比对，异步记录调用活跃度，无损接口延迟。兼容 `vx_live_` 前缀密钥。
- **与 Varxs 主站数据互通**：直连 MySQL `varxs` 数据库，与 Next.js 主站共享 `users`、`api_keys` 等核心数据表。
- **沉浸式现代 API 文档与在线沙箱**：内置零依赖原生交互式 API 文档，UI 深度对齐 Varxs 官网黑白灰极简美学，支持实时搜索、亮暗模式无缝切换与在线接口调试沙箱（Try It Out）。

---

## 🛠️ 快速启动

### 1. 配置文件
服务默认会优先读取当前目录的 `.env`，如未配置则自动从上级目录 `varxs-main/.env.local` 继承 MySQL 配置：

```env
PORT=8080
ENV=development

DATABASE_HOST=127.0.0.1
DATABASE_PORT=3306
DATABASE_USER=root
DATABASE_PASSWORD=test123
DATABASE_NAME=varxs

BASE_URL=http://localhost:8080
FRONTEND_URL=http://localhost:3000
```

### 2. 运行服务

```bash
# 开发模式直接运行
go run ./cmd/server

# 或使用已编译好的二进制文件 (Windows)
./bin/varxs-api.exe
```

启动成功后控制台输出：
```
==========================================================
   ⚡ Varxs Golang Open API Gateway is Running
   • API 服务地址  : http://localhost:8080
   • 交互式文档 UI : http://localhost:8080/docs
   • OpenAPI 规范  : http://localhost:8080/openapi.json
   • 数据库状态    : 127.0.0.1:3306 (varxs)
==========================================================
```

---

## 📖 API 端点总览

| 端点 | 请求方式 | 鉴权要求 | 说明 |
| :--- | :--- | :--- | :--- |
| `/docs` | `GET` | 公开 | 交互式 API 文档与在线调试沙箱 |
| `/openapi.json` | `GET` | 公开 | OpenAPI 3.1 标准 JSON 规范描述 |
| `/health` | `GET` | 公开 | 系统健康探针、协程并发数与 MySQL 存活检测 |

---

## 🔑 接口鉴权与调用示例

在 Varxs 个人中心（`http://localhost:3000/profile`）生成 API Key 后，在请求头携带即可：

```bash
curl -X GET "http://localhost:8080/api/v1/user" \
  -H "Authorization: Bearer varxs_key_your_api_key_here"
```

响应示例：
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "keyName": "生产环境服务密钥",
    "user": {
      "id": "cm018...",
      "name": "CloudStar",
      "email": "cloudstarx@outlook.com",
      "emailVerified": "2026-10-14T10:00:00Z",
      "role": "user",
      "createdAt": "2026-10-14T08:00:00Z"
    }
  },
  "timestamp": 1776081600
}
```

