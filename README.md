# Varxs Open API (Golang)

基于 Go (Golang) + Gin + MySQL 构建的企业级高性能开放平台 API 服务端，具备 **Web 安装向导自举与安全锁 (`/install`)**、微秒级 API Key 鉴权、与 Varxs 主站无缝共享用户与通行密钥凭据、以及与官网极简风格 100% 对齐的自动化交互式 API 开发者文档。

---

## 🚀 核心特性

- **一键 Web 安装向导与安全锁 (`/install`)**：
  - 内置开箱即用的暗黑质感单页面 Web 安装向导，单 Go 二进制零外部运行时依赖；
  - 支持环境自检、MySQL 实时连通性探测、自动创建数据库、内置执行 DDL 建表脚本；
  - 自动生成 `.env` 与超级管理员 API Key，写入 `install.lock` 永久锁定并自动热重载连接池。
- **极致性能**：基于 Gin 高性能轻量路由与 MySQL 连接池，提供毫秒级响应能力。
- **微秒级密钥鉴权**：严格遵循 `Authorization: Bearer varxs_key_...` 标准，SHA-256 安全哈希比对，异步记录调用活跃度，无损接口延迟。兼容 `vx_live_` 前缀密钥。
- **与 Varxs 主站数据互通**：直连 MySQL `varxs` 数据库，与 Next.js 主站共享 `users`、`apiKeys` 等核心数据表。
- **沉浸式现代 API 文档与在线沙箱**：内置零依赖原生交互式 API 文档，UI 深度对齐 Varxs 官网黑白灰极简美学，支持实时搜索与在线接口调试沙箱（Try It Out）。

---

## 🛠️ 快速启动

### 方式一：Web 安装向导（推荐初次部署）

直接启动服务：
```bash
go run ./cmd/server
# 或使用编译产物
./bin/server.exe
```

在浏览器中打开：
```
http://localhost:8080/install
```
填写主站已有的 MySQL 数据库名称与连接密码，点击测试连接并一键保存。系统将直接挂接主站数据并生成 `install.lock`，绝不修改、覆盖或重建主站已有数据表。

### 方式二：手工配置 `.env`

在项目根目录创建或编辑 `.env`：
```env
PORT=8080
ENV=production

DATABASE_HOST=127.0.0.1
DATABASE_PORT=3306
DATABASE_USER=root
DATABASE_PASSWORD=your_password
DATABASE_NAME=varxs

BASE_URL=https://api.varxs.com
FRONTEND_URL=https://varxs.com
AUTH_SECRET=your_32_bytes_random_secret
INSTALLED=true
```

创建 `install.lock` 标识系统已安装：
```bash
echo '{"installedAt":"2026-10-17T00:00:00Z","version":"1.0.0"}' > install.lock
```

---

## 📖 API 端点总览

| 端点 | 请求方式 | 鉴权要求 | 说明 |
| :--- | :--- | :--- | :--- |
| `/` | `GET` | 公开 | 便捷重定向（未安装重定向至 `/install`，已安装重定向至 `/docs`） |
| `/install` | `GET` | 未锁定公开 | Web 全自动系统安装向导界面（已锁定返回 404） |
| `/install/api/env` | `GET` | 未锁定公开 | 宿主环境自检探针（OS、架构、写权限等） |
| `/install/api/test-db`| `POST` | 未锁定公开 | 测试 MySQL 连通性并检测目标库是否存在 |
| `/install/api/run` | `POST` | 未锁定公开 | 执行一键初始化（建库、执行建表 DDL、写配置与安全锁） |
| `/docs` | `GET` | 公开 | 交互式 API 文档与在线调试沙箱 |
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
