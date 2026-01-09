# 全栈论坛系统

一个基于Go后端和Vue 3前端的全栈论坛/社区系统，支持用户管理、主题讨论、帖子发布、回复互动和投票功能。

## 技术栈

### 后端
- **语言**：Go 1.24.5
- **Web框架**：Gin v1.11.0
- **ORM**：GORM v1.31.1
- **数据库**：OpenGauss（PostgreSQL兼容）
- **认证**：JWT (golang-jwt/jwt/v5 v5.3.0)
- **配置管理**：Viper v1.21.0

### 前端
- **框架**：Vue 3.5.24 (Composition API)
- **构建工具**：Vite 7.2.4
- **UI组件库**：Element Plus 2.13.0
- **路由管理**：Vue Router 4.6.4
- **状态管理**：Pinia 3.0.4
- **HTTP客户端**：Axios 1.13.2

## 项目结构

```
fine/
├── backend/          # Go后端项目
│   ├── cmd/         # 应用入口
│   ├── configs/     # 配置文件
│   ├── internal/    # 业务逻辑
│   └── pkg/         # 公共包
├── fontend/         # Vue前端项目
│   └── vue-forum/   # 前端应用
└── doc/            # 项目文档
    ├── 应用需求.md
    ├── 系统设计.md
    ├── 数据库报告.md
    └── api规范.md
```

## 快速开始

### 前置要求

- Go 1.24.5+
- Node.js 18+
- Docker（用于运行OpenGauss数据库）
- Git

### 1. 数据库设置

本项目使用OpenGauss数据库（PostgreSQL兼容），通过Docker快速启动。

#### 启动OpenGauss容器

```bash
# 拉取并启动OpenGauss容器
docker run --name opengauss --privileged=true -p 5432:5432 -d -e GS_PASSWORD=Abcd1234@ opengauss:6.0.2

# 进入容器
docker exec -it opengauss /bin/bash

# 切换到omm用户
su - omm

# 连接数据库
gsql -d postgres -p 5432
```

#### 创建数据库和用户

在gsql命令行中执行：

```sql
-- 创建用户（密码必须包含大小写字母、数字）
create user testplayer with password "testPlayer123";

-- 授予权限（注意：用户名大小写敏感）
GRANT ALL PRIVILEGES TO testplayer;

-- 创建数据库
create database testdatabase owner testplayer;

-- 退出gsql
\q

-- 使用新用户连接数据库
gsql -d testdatabase -p 5432 -U testplayer
```
#### 数据库配置调整

编辑 `backend/configs/config.yaml` 文件：

```yaml
database:
  host: "localhost"      # 数据库主机地址
  port: "5432"          # 数据库端口
  user: "testplayer"    # 数据库用户名
  password: "testPlayer123"  # 数据库密码
  dbname: "testdatabase"      # 数据库名称
```

> 💡 **提示**：首次启动后端时，GORM会自动创建所有表结构，无需手动建表。

### 2. 后端服务器启动

#### 安装依赖

```bash
cd backend

# 下载Go依赖
go mod download

# 整理依赖
go mod tidy
```

#### 配置后端

编辑 `backend/configs/config.yaml`：

```yaml
server:
  port: "8080"          # 服务端口
  env: "development"    # 运行环境（development/production）

database:
  host: "localhost"
  port: "5432"
  user: "testplayer"
  password: "testPlayer123"
  dbname: "testdatabase"

jwt:
  secret: "your-jwt-secret-key-change-in-production"  # JWT密钥（生产环境必须修改）
  expire_hours: 24     # Token有效期（小时）

upload:
  upload_dir: "./uploads/avatars"  # 头像上传目录
  max_file_size: 5242880         # 最大文件大小（5MB）
  base_url: "/uploads"             # 上传文件访问路径
```

#### 启动后端服务

```bash
# 运行后端服务
go run cmd/main.go
```

成功启动后，会看到以下输出：

```
Successfully connected to OpenGauss database!
[GIN-debug] Listening and serving HTTP on :8080
```

#### 验证后端服务

```bash
# 测试健康检查接口
curl http://localhost:8080/health

# 预期响应：
# {"code":200,"message":"OK","data":null}
```

### 3. 前端Demo启动

#### 安装依赖

```bash
cd fontend/vue-forum

# 安装npm依赖
npm install
```

#### 配置前端

前端API地址配置在 `src/api/index.js` 文件中：

```javascript
const baseURL = 'http://localhost:8080/api/v1'
```

如需修改后端地址，编辑 `src/api/index.js` 文件。

#### 启动前端开发服务器

```bash
# 启动开发服务器
npm run dev
```

成功启动后，会看到以下输出：

```
  VITE v7.2.4  ready in 1234 ms

  ➜  Local:   http://localhost:5173/
  ➜  Network: http://192.168.x.x:5173/
```

#### 访问应用

在浏览器中打开：`http://localhost:5173/`

### 4. 配置调整总结

| 配置文件 | 说明 | 调整方式 |
|---------|------|---------|
| `backend/configs/config.yaml` | 后端配置（端口、数据库、JWT） | 直接编辑YAML文件 |
| `fontend/vue-forum/src/api/index.js` | 前端API地址 | 编辑baseURL变量 |
| `fontend/vue-forum/vite.config.js` | Vite配置（端口、路径别名） | 编辑配置对象 |

## 使用指南

### 注册和登录

1. 访问 `http://localhost:5173/`
2. 点击右上角"注册"按钮
3. 填写用户名、邮箱、密码进行注册
4. 注册后使用用户名和密码登录

### 创建内容

- **创建主题**：登录后访问"创建主题"页面
- **发布帖子**：登录后访问"发布帖子"页面
- **回复帖子**：在帖子详情页底部输入回复内容
- **投票**：点击帖子或回复的点赞/点踩按钮

### 管理员设置

1. 注册一个新用户
2. 连接数据库，将该用户的 `is_admin` 字段设置为 `true`：

```sql
UPDATE users SET is_admin = true WHERE username = 'your_username';
```

3. 重新登录以获取管理员权限

## 项目文档

更多详细信息请查看 `./doc/` 目录：

- **[应用需求.md](./doc/应用需求.md)** - 应用功能需求和已实现功能列表
- **[系统设计.md](./doc/系统设计.md)** - 系统架构设计、技术栈、模块划分
- **[数据库报告.md](./doc/数据库报告.md)** - 数据库表结构、ER图、CRUD操作示例
- **[api规范.md](./doc/prompt/api规范.md)** - API接口规范文档

## 常见问题

### 数据库连接失败

**症状**：启动后端时报错 "数据库初始化失败"

**解决方案**：
1. 确认OpenGauss容器正在运行：`docker ps | grep opengauss`
2. 验证数据库配置是否正确（`backend/configs/config.yaml`）
3. 检查数据库用户名和密码是否正确
4. 确认防火墙设置允许5432端口

### JWT Token无效

**症状**：前端请求返回401错误

**解决方案**：
1. 清除浏览器localStorage中的token
2. 重新登录获取新Token
3. 检查后端JWT secret配置是否与前端一致

### CORS错误

**症状**：前端请求被浏览器阻止

**解决方案**：
1. 确认后端CORS配置包含前端地址（`http://localhost:5173`）
2. 检查前端API地址配置是否正确
