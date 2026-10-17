# Varxs Open API (Golang)

基于 Go (Golang) + Gin + MySQL 构建的企业级高性能开放平台 API 服务端，具备开箱即用的 `.env` 环境变量驱动、微秒级 API Key 鉴权、与 Varxs 主站无缝共享用户与通行密钥凭据、以及与官网极简风格 100% 对齐的自动化交互式 API 开发者文档。

---

## 🚀 核心特性

- **直接使用 `.env` 极简配置**：直接读取标准 `.env` 文件，零冗余开箱即连，无缝共享主站 MySQL 数据库。
- **极致性能**：基于 Gin 高性能轻量路由与 MySQL 连接池，提供毫秒级高并发响应能力。
- **微秒级密钥鉴权**：严格遵循 `Authorization: Bearer varxs_key_...` 标准，SHA-256 安全哈希比对，异步记录调用活跃度，无损接口延迟。兼容 `vx_live_` 前缀密钥。
- **与 Varxs 主站数据互通**：直连主站 MySQL `varxs` 数据库，与 Next.js 主站共享 `users`、`apiKeys` 等核心数据表。
- **沉浸式现代 API 文档与在线沙箱**：内置零依赖原生交互式 API 文档，UI 深度对齐 Varxs 官网黑白灰极简美学，支持实时搜索与在线接口调试沙箱（Try It Out）。

---

## 🛠️ 快速配置与启动

### 1. 配置 `.env`
在项目根目录下创建或编辑 `.env` 文件（参考 `.env.example`）：

```env
# 服务端口与环境
PORT=8080
ENV=production

# MySQL 数据库配置 (直连主站 varxs 数据库)
DATABASE_HOST=127.0.0.1
DATABASE_PORT=3306
DATABASE_USER=root
DATABASE_PASSWORD=your_mysql_password
DATABASE_NAME=varxs

# 平台对外地址
BASE_URL=https://api.varxs.com
FRONTEND_URL=https://varxs.com
```

### 2. 运行服务

#### 本地启动
```bash
go run ./cmd/server
```

#### Linux 服务器生产环境一键部署 (linux-amd64)
在项目根目录运行自带的部署脚本：
```bash
chmod +x deploy.sh
sudo ./deploy.sh
```
或直接解压预编译的发布包 `bin/varxs-api-linux-amd64.tar.gz` 后运行。

启动成功后控制台输出：
```
==========================================================
   ⚡ Varxs Open API Gateway is Running (.env Mode)
   • API 服务地址  : https://api.varxs.com
   • 交互式文档 UI : https://api.varxs.com/docs
   • OpenAPI 规范  : https://api.varxs.com/openapi.json
   • 数据库配置    : 127.0.0.1:3306 (varxs)
==========================================================
```

---

## 📖 API 端点总览

| 端点 | 请求方式 | 鉴权要求 | 说明 |
| :--- | :--- | :--- | :--- |
| `/` | `GET` | 公开 | 便捷重定向至 `/docs` 交互式文档 |
| `/docs` | `GET` | 公开 | 极简原生交互式 API 开发者文档与在线沙箱 |
| `/openapi.json` | `GET` | 公开 | OpenAPI 3.1 标准 JSON 规范描述 |
| `/health` | `GET` | 公开 | 系统健康探针、协程并发数与 MySQL 存活检测 |
| `/api/v1/health` | `GET` | 公开 | API v1 专用健康探针 |
| `/api/v1/user/me` | `GET` | Bearer Key | 获取当前 API Key 所绑定的用户档案 |
| `/api/v1/keys` | `GET` | Bearer Key | 获取当前用户的所有 API Key 列表 (脱敏前缀) |

---

## 🔑 接口鉴权与调用示例

在请求头附带您的 API Key：

```bash
curl -X GET "http://localhost:8080/api/v1/user/me" \
  -H "Authorization: Bearer varxs_key_your_api_key_here"
```

响应示例：
```json
{
  "code": 200,
  "message": "获取当前认证用户信息成功",
  "data": {
    "id": "cly1234567890",
    "name": "CloudStar",
    "email": "cloudstarx@outlook.com",
    "emailVerified": "2026-10-14T10:00:00Z",
    "role": "developer",
    "createdAt": "2026-10-14T08:00:00Z"
  },
  "timestamp": 1776081600
}
```
