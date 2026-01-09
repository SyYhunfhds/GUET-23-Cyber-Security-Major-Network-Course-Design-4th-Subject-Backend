# Gin+Svelte Starter Kit 2025-12-03

学习、验证和模块化基于 Gin 和 Svelte 的前后端分离框架

## 项目简介

这是一个用于学习和实践全栈开发的演示项目，主要目的是探索和验证基于 Gin（Go）和 Svelte（TypeScript）的前后端分离架构。项目实现了基本的用户认证功能，包括注册、登录和验证码机制。

## 技术栈

### 后端 (Go)
- Web 框架: Gin
- 数据库: PostgreSQL (通过 GORM ORM)
- 缓存: Redis (用于 Session 管理和验证码存储)
- 验证码: base64Captcha
- 日志: zap
- 配置管理: viper

### 前端 (TypeScript)
- 框架: Svelte/SvelteKit
- 构建工具: Vite
- CSS 框架: TailwindCSS + DaisyUI
- HTTP 客户端: Fetch API

## 功能特性

1. 用户注册
2. 用户登录/登出
3. 图形验证码 (CAPTCHA)
4. Session 认证机制
5. CORS 跨域支持
6. 输入验证和错误处理

## 项目结构

```
.
├── DTO/                 # 数据传输对象
├── controllers/         # 控制器层
├── core/                # 核心配置
├── frontend/            # 前端代码
├── middlewares/         # 中间件
├── models/              # 数据模型
├── routers/             # 路由配置
├── services/            # 业务逻辑层
└── tools/               # 工具类
```

## API 接口

### 认证相关
- `POST /api/v1/auth/register` - 用户注册
- `POST /api/v1/auth/login` - 用户登录
- `GET /api/v1/auth/logout` - 用户登出

### 验证码相关
- `GET /api/v1/captcha/` - 获取验证码

## 配置要求

1. Go 1.21+
2. Node.js 18+
3. PostgreSQL 数据库
4. Redis 服务器

## 安装与运行

### 后端

1. 复制配置文件模板：
   ```
   cp config.yaml.example config.yaml
   ```

2. 修改 `config.yaml` 中的数据库和 Redis 配置

3. 安装依赖并运行：
   ```
   go mod tidy
   go run main.go
   ```

### 前端

1. 进入前端目录并安装依赖：
   ```
   cd frontend
   npm install
   ```

2. 启动开发服务器：
   ```
   npm run dev
   ```

## 开发注意事项

1. 后端运行在 `localhost:8080`
2. 前端开发服务器运行在 `localhost:5173`
3. 确保 PostgreSQL 和 Redis 服务正在运行
4. 注意跨域配置是否正确

## 已知问题

参见 [issues.md](../docs/issues.md) 文件了解已知问题及解决方案。

## 学习目标

本项目旨在帮助开发者：

1. 理解 Go + Gin 构建 RESTful API 的最佳实践
2. 掌握 Svelte/SvelteKit 前端开发技巧
3. 学习前后端分离架构的设计与实现
4. 实践 JWT/Session 认证机制
5. 熟悉现代化 Web 开发工具链

## 许可证

MIT