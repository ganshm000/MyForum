# 前端 API 规范文档

## 1. 概述

### 1.1 项目信息
- **项目名称**: 社区论坛系统
- **API 版本**: v1
- **基础 URL**: `http://localhost:8080/api/v1`
- **开发环境**: http://localhost:8080
- **生产环境**: （待配置）

### 1.2 认证方式
本项目使用 JWT (JSON Web Token) 进行身份认证。

- **Token 获取**: 通过登录接口 (`POST /api/v1/auth/login`) 获取
- **Token 有效期**: 24 小时
- **Token 使用**: 在需要认证的接口请求头中添加 `Authorization: Bearer <token>`

### 1.3 响应格式标准

所有 API 响应统一使用以下 JSON 格式：

**成功响应:**
```json
{
  "code": 200,
  "message": "操作成功",
  "data": {
    // 业务数据
  }
}
```

**错误响应:**
```json
{
  "code": 400,
  "message": "错误描述信息"
}
```

### 1.4 HTTP 状态码说明
- `200 OK`: 请求成功
- `400 Bad Request`: 请求参数错误
- `401 Unauthorized`: 未授权或 Token 无效
- `404 Not Found`: 资源不存在
- `500 Internal Server Error`: 服务器内部错误

---

## 2. 认证模块

### 2.1 用户注册

**接口地址**: `POST /api/v1/auth/register`

**认证要求**: 无需认证

**请求参数**:

| 参数 | 类型 | 必填 | 说明 | 验证规则 | 示例 |
|------|------|------|------|----------|------|
| username | string | 是 | 用户名 | 3-50 个字符 | "john_doe" |
| email | string | 是 | 邮箱地址 | 必须是有效的邮箱格式 | "john@example.com" |
| password | string | 是 | 密码 | 最少 6 个字符 | "password123" |

**请求示例**:
```json
{
  "username": "john_doe",
  "email": "john@example.com",
  "password": "password123"
}
```

**成功响应**:
```json
{
  "code": 200,
  "message": "注册成功",
  "data": null
}
```

**错误响应**:
```json
{
  "code": 400,
  "message": "该邮箱已被注册"
}
```

---

### 2.2 用户登录

**接口地址**: `POST /api/v1/auth/login`

**认证要求**: 无需认证

**请求参数**:

| 参数 | 类型 | 必填 | 说明 | 验证规则 | 示例 |
|------|------|------|------|----------|------|
| username | string | 是 | 用户名 | 不能为空 | "john_doe" |
| password | string | 是 | 密码 | 不能为空 | "password123" |

**请求示例**:
```json
{
  "username": "john_doe",
  "password": "password123"
}
```

**成功响应**:
```json
{
  "code": 200,
  "message": "登录成功",
  "data": {
    "user": {
      "id": 1,
      "username": "john_doe",
      "email": "john@example.com",
      "avatar": "",
      "bio": "",
      "up_votes": 0,
      "down_votes": 0,
      "created_at": "2025-12-31T10:00:00Z"
    },
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  }
}
```

**错误响应**:
```json
{
  "code": 401,
  "message": "用户名或密码错误"
}
```

---

## 3. 用户模块

### 3.1 获取当前用户信息

**接口地址**: `GET /api/v1/users/profile`

**认证要求**: 需要认证（需要在请求头中携带 JWT Token）

**请求头**:
```
Authorization: Bearer <your-jwt-token>
```

**路径参数**: 无

**请求示例**:
```bash
GET /api/v1/users/profile
```

**成功响应**:
```json
{
  "code": 200,
  "message": "获取成功",
  "data": {
    "id": 1,
    "username": "john_doe",
    "email": "john@example.com",
    "avatar": "/uploads/avatars/user1.png",
    "bio": "这是我的个人简介",
    "up_votes": 15,
    "down_votes": 2,
    "created_at": "2025-12-31T10:00:00Z"
  }
}
```

**错误响应**:
```json
{
  "code": 401,
  "message": "未授权访问"
}
```

---

### 3.2 更新用户资料

**接口地址**: `PUT /api/v1/users/profile`

**认证要求**: 需要认证

**请求头**:
```
Authorization: Bearer <your-jwt-token>
Content-Type: application/json
```

**请求参数**:

| 参数 | 类型 | 必填 | 说明 | 验证规则 | 示例 |
|------|------|------|------|----------|------|
| avatar | string | 否 | 头像 URL | 必须是有效的 URL | "http://example.com/avatar.png" |
| bio | string | 否 | 个人简介 | 最多 500 个字符 | "这是我的个人简介" |

**请求示例**:
```json
{
  "avatar": "http://example.com/avatar.png",
  "bio": "这是我的个人简介"
}
```

**成功响应**:
```json
{
  "code": 200,
  "message": "更新成功",
  "data": {
    "id": 1,
    "username": "john_doe",
    "email": "john@example.com",
    "avatar": "http://example.com/avatar.png",
    "bio": "这是我的个人简介",
    "up_votes": 15,
    "down_votes": 2,
    "created_at": "2025-12-31T10:00:00Z"
  }
}
```

**错误响应**:
```json
{
  "code": 400,
  "message": "请求参数错误: bio 字段超过最大长度"
}
```

---

### 3.3 上传头像

**接口地址**: `POST /api/v1/users/avatar`

**认证要求**: 需要认证

**请求头**:
```
Authorization: Bearer <your-jwt-token>
Content-Type: multipart/form-data
```

**请求参数**: 
- 文件上传（当前为模拟实现，返回默认头像 URL）

**成功响应**:
```json
{
  "code": 200,
  "message": "头像上传成功",
  "data": {
    "avatar": "/uploads/avatars/default.png"
  }
}
```

**错误响应**:
```json
{
  "code": 401,
  "message": "未授权访问"
}
```

---

### 3.4 根据 ID 获取用户信息

**接口地址**: `GET /api/v1/users/:id`

**认证要求**: 需要认证

**请求头**:
```
Authorization: Bearer <your-jwt-token>
```

**路径参数**:

| 参数 | 类型 | 必填 | 说明 | 示例 |
|------|------|------|------|------|
| id | number | 是 | 用户 ID | 1 |

**请求示例**:
```bash
GET /api/v1/users/1
```

**成功响应**:
```json
{
  "code": 200,
  "message": "获取成功",
  "data": {
    "id": 1,
    "username": "john_doe",
    "email": "john@example.com",
    "avatar": "",
    "bio": "",
    "up_votes": 15,
    "down_votes": 2,
    "created_at": "2025-12-31T10:00:00Z"
  }
}
```

**错误响应**:
```json
{
  "code": 400,
  "message": "无效的用户ID"
}
```

---

### 3.5 获取用户统计信息

**接口地址**: `GET /api/v1/users/:id/stats`

**认证要求**: 无需认证（公开接口）

**路径参数**:

| 参数 | 类型 | 必填 | 说明 | 示例 |
|------|------|------|------|------|
| id | number | 是 | 用户 ID | 1 |

**请求示例**:
```bash
GET /api/v1/users/1/stats
```

**成功响应**:
```json
{
  "code": 200,
  "message": "获取用户统计成功",
  "data": {
    "id": 1,
    "username": "john_doe",
    "post_count": 10,
    "reply_count": 25,
    "up_votes": 15,
    "down_votes": 2,
    "received_up": 50,
    "received_down": 5
  }
}
```

**错误响应**:
```json
{
  "code": 400,
  "message": "无效的用户ID"
}
```

---

## 4. 话题模块

### 4.1 获取所有话题

**接口地址**: `GET /api/v1/topics`

**认证要求**: 无需认证（公开接口）

**请求参数**: 无

**请求示例**:
```bash
GET /api/v1/topics
```

**成功响应**:
```json
{
  "code": 200,
  "message": "获取话题列表成功",
  "data": [
    {
      "id": 1,
      "name": "技术讨论",
      "description": "讨论各种技术话题",
      "creator_id": 1,
      "created_at": "2025-12-31T10:00:00Z",
      "updated_at": "2025-12-31T10:00:00Z",
      "creator": {
        "id": 1,
        "username": "john_doe",
        "email": "john@example.com",
        "avatar": "",
        "bio": "",
        "up_votes": 15,
        "down_votes": 2,
        "created_at": "2025-12-31T10:00:00Z"
      },
      "posts": [],
      "post_count": 0
    }
  ]
}
```

---

### 4.2 获取话题详情

**接口地址**: `GET /api/v1/topics/:id`

**认证要求**: 无需认证（公开接口）

**路径参数**:

| 参数 | 类型 | 必填 | 说明 | 示例 |
|------|------|------|------|------|
| id | number | 是 | 话题 ID | 1 |

**请求示例**:
```bash
GET /api/v1/topics/1
```

**成功响应**:
```json
{
  "code": 200,
  "message": "获取话题成功",
  "data": {
    "id": 1,
    "name": "技术讨论",
    "description": "讨论各种技术话题",
    "creator_id": 1,
    "created_at": "2025-12-31T10:00:00Z",
    "updated_at": "2025-12-31T10:00:00Z",
    "creator": {
      "id": 1,
      "username": "john_doe",
      "email": "john@example.com",
      "avatar": "",
      "bio": "",
      "up_votes": 15,
      "down_votes": 2,
      "created_at": "2025-12-31T10:00:00Z"
    },
    "posts": [],
    "post_count": 0
  }
}
```

**错误响应**:
```json
{
  "code": 404,
  "message": "获取话题失败: topic not found"
}
```

---

### 4.3 获取话题及其帖子

**接口地址**: `GET /api/v1/topics/:id/posts`

**认证要求**: 无需认证（公开接口）

**路径参数**:

| 参数 | 类型 | 必填 | 说明 | 示例 |
|------|------|------|------|------|
| id | number | 是 | 话题 ID | 1 |

**查询参数**:

| 参数 | 类型 | 必填 | 默认值 | 说明 | 示例 |
|------|------|------|--------|------|------|
| page | number | 否 | 1 | 页码 | 1 |
| page_size | number | 否 | 10 | 每页数量（最大 100） | 10 |
| sort_by | string | 否 | time | 排序方式（time/hot） | "time" |

**请求示例**:
```bash
GET /api/v1/topics/1/posts?page=1&page_size=10&sort_by=time
```

**成功响应**:
```json
{
  "code": 200,
  "message": "获取话题详情成功",
  "data": {
    "id": 1,
    "name": "技术讨论",
    "description": "讨论各种技术话题",
    "creator_id": 1,
    "created_at": "2025-12-31T10:00:00Z",
    "updated_at": "2025-12-31T10:00:00Z",
    "creator": {
      "id": 1,
      "username": "john_doe",
      "email": "john@example.com",
      "avatar": "",
      "bio": "",
      "up_votes": 15,
      "down_votes": 2,
      "created_at": "2025-12-31T10:00:00Z"
    },
    "posts": [
      {
        "id": 1,
        "title": "如何学习 Go 语言",
        "content": "我想学习 Go 语言，有什么好的建议吗？",
        "owner_id": 1,
        "topic_id": 1,
        "reply_count": 5,
        "up_votes": 10,
        "down_votes": 0,
        "created_at": "2025-12-31T10:00:00Z",
        "updated_at": "2025-12-31T10:00:00Z"
      }
    ],
    "post_count": 1
  }
}
```

---

### 4.4 创建话题

**接口地址**: `POST /api/v1/topics`

**认证要求**: 需要认证

**请求头**:
```
Authorization: Bearer <your-jwt-token>
Content-Type: application/json
```

**请求参数**:

| 参数 | 类型 | 必填 | 说明 | 验证规则 | 示例 |
|------|------|------|------|----------|------|
| name | string | 是 | 话题名称 | 1-100 个字符 | "技术讨论" |
| description | string | 否 | 话题描述 | 最多 500 个字符 | "讨论各种技术话题" |

**请求示例**:
```json
{
  "name": "技术讨论",
  "description": "讨论各种技术话题"
}
```

**成功响应**:
```json
{
  "code": 200,
  "message": "创建话题成功",
  "data": {
    "id": 1,
    "name": "技术讨论",
    "description": "讨论各种技术话题",
    "creator_id": 1,
    "created_at": "2025-12-31T10:00:00Z",
    "updated_at": "2025-12-31T10:00:00Z"
  }
}
```

**错误响应**:
```json
{
  "code": 400,
  "message": "参数错误: name 字段不能为空"
}
```

---

### 4.5 更新话题

**接口地址**: `PUT /api/v1/topics/:id`

**认证要求**: 需要认证

**请求头**:
```
Authorization: Bearer <your-jwt-token>
Content-Type: application/json
```

**路径参数**:

| 参数 | 类型 | 必填 | 说明 | 示例 |
|------|------|------|------|------|
| id | number | 是 | 话题 ID | 1 |

**请求参数**:

| 参数 | 类型 | 必填 | 说明 | 验证规则 | 示例 |
|------|------|------|------|----------|------|
| name | string | 否 | 话题名称 | 1-100 个字符 | "技术讨论" |
| description | string | 否 | 话题描述 | 最多 500 个字符 | "讨论各种技术话题" |

**请求示例**:
```json
{
  "name": "技术讨论",
  "description": "讨论各种技术话题"
}
```

**成功响应**:
```json
{
  "code": 200,
  "message": "更新话题成功",
  "data": {
    "id": 1,
    "name": "技术讨论",
    "description": "讨论各种技术话题",
    "creator_id": 1,
    "created_at": "2025-12-31T10:00:00Z",
    "updated_at": "2025-12-31T11:00:00Z"
  }
}
```

---

### 4.6 删除话题

**接口地址**: `DELETE /api/v1/topics/:id`

**认证要求**: 需要认证

**请求头**:
```
Authorization: Bearer <your-jwt-token>
```

**路径参数**:

| 参数 | 类型 | 必填 | 说明 | 示例 |
|------|------|------|------|------|
| id | number | 是 | 话题 ID | 1 |

**请求示例**:
```bash
DELETE /api/v1/topics/1
```

**成功响应**:
```json
{
  "code": 200,
  "message": "删除话题成功",
  "data": null
}
```

**错误响应**:
```json
{
  "code": 500,
  "message": "删除话题失败: topic not found"
}
```

---

## 5. 帖子模块

### 5.1 获取帖子列表

**接口地址**: `GET /api/v1/posts`

**认证要求**: 无需认证（公开接口）

**查询参数**:

| 参数 | 类型 | 必填 | 默认值 | 说明 | 验证规则 | 示例 |
|------|------|------|--------|------|----------|------|
| page | number | 否 | 1 | 页码 | 最小值为 1 | 1 |
| page_size | number | 否 | 10 | 每页数量 | 1-100 | 10 |
| topic_id | number | 否 | - | 按话题筛选 | - | 1 |
| author_id | number | 否 | - | 按作者筛选 | - | 1 |
| sort_by | string | 否 | - | 排序方式 | time/hot | "time" |

**请求示例**:
```bash
GET /api/v1/posts?page=1&page_size=10&topic_id=1&sort_by=time
```

**成功响应**:
```json
{
  "code": 200,
  "message": "获取帖子列表成功",
  "data": {
    "posts": [
      {
        "id": 1,
        "title": "如何学习 Go 语言",
        "content": "我想学习 Go 语言，有什么好的建议吗？",
        "owner_id": 1,
        "topic_id": 1,
        "reply_count": 5,
        "up_votes": 10,
        "down_votes": 0,
        "created_at": "2025-12-31T10:00:00Z",
        "updated_at": "2025-12-31T10:00:00Z",
        "author": {
          "id": 1,
          "username": "john_doe",
          "email": "john@example.com",
          "avatar": "",
          "bio": "",
          "up_votes": 15,
          "down_votes": 2,
          "created_at": "2025-12-31T10:00:00Z"
        },
        "topic": {
          "id": 1,
          "name": "技术讨论",
          "description": "讨论各种技术话题",
          "creator_id": 1,
          "created_at": "2025-12-31T10:00:00Z",
          "updated_at": "2025-12-31T10:00:00Z"
        }
      }
    ],
    "total": 100,
    "page": 1,
    "page_size": 10,
    "total_pages": 10
  }
}
```

---

### 5.2 获取帖子详情

**接口地址**: `GET /api/v1/posts/:id`

**认证要求**: 无需认证（公开接口）

**路径参数**:

| 参数 | 类型 | 必填 | 说明 | 示例 |
|------|------|------|------|------|
| id | number | 是 | 帖子 ID | 1 |

**请求示例**:
```bash
GET /api/v1/posts/1
```

**成功响应**:
```json
{
  "code": 200,
  "message": "获取成功",
  "data": {
    "id": 1,
    "title": "如何学习 Go 语言",
    "content": "我想学习 Go 语言，有什么好的建议吗？",
    "owner_id": 1,
    "topic_id": 1,
    "reply_count": 5,
    "up_votes": 10,
    "down_votes": 0,
    "created_at": "2025-12-31T10:00:00Z",
    "updated_at": "2025-12-31T10:00:00Z",
    "author": {
      "id": 1,
      "username": "john_doe",
      "email": "john@example.com",
      "avatar": "",
      "bio": "",
      "up_votes": 15,
      "down_votes": 2,
      "created_at": "2025-12-31T10:00:00Z"
    },
    "topic": {
      "id": 1,
      "name": "技术讨论",
      "description": "讨论各种技术话题",
      "creator_id": 1,
      "created_at": "2025-12-31T10:00:00Z",
      "updated_at": "2025-12-31T10:00:00Z"
    },
    "replies": []
  }
}
```

**错误响应**:
```json
{
  "code": 404,
  "message": "帖子未找到"
}
```

---

### 5.3 按用户获取帖子

**接口地址**: `GET /api/v1/users/:id/posts`

**认证要求**: 无需认证（公开接口）

**路径参数**:

| 参数 | 类型 | 必填 | 说明 | 示例 |
|------|------|------|------|------|
| id | number | 是 | 用户 ID | 1 |

**查询参数**:

| 参数 | 类型 | 必填 | 默认值 | 说明 | 示例 |
|------|------|------|--------|------|------|
| page | number | 否 | 1 | 页码 | 1 |
| size | number | 否 | 10 | 每页数量 | 10 |

**请求示例**:
```bash
GET /api/v1/users/1/posts?page=1&size=10
```

**成功响应**:
```json
{
  "code": 200,
  "message": "获取成功",
  "data": {
    "posts": [
      {
        "id": 1,
        "title": "如何学习 Go 语言",
        "content": "我想学习 Go 语言，有什么好的建议吗？",
        "owner_id": 1,
        "topic_id": 1,
        "reply_count": 5,
        "up_votes": 10,
        "down_votes": 0,
        "created_at": "2025-12-31T10:00:00Z",
        "updated_at": "2025-12-31T10:00:00Z"
      }
    ],
    "total": 10,
    "page": 1,
    "page_size": 10
  }
}
```

---

### 5.4 创建帖子

**接口地址**: `POST /api/v1/posts`

**认证要求**: 需要认证

**请求头**:
```
Authorization: Bearer <your-jwt-token>
Content-Type: application/json
```

**请求参数**:

| 参数 | 类型 | 必填 | 说明 | 验证规则 | 示例 |
|------|------|------|------|----------|------|
| title | string | 是 | 帖子标题 | 不能为空 | "如何学习 Go 语言" |
| content | string | 是 | 帖子内容 | 不能为空，最多 1024 字符 | "我想学习 Go 语言..." |
| topic_id | number | 是 | 话题 ID | 必须存在 | 1 |

**请求示例**:
```json
{
  "title": "如何学习 Go 语言",
  "content": "我想学习 Go 语言，有什么好的建议吗？",
  "topic_id": 1
}
```

**成功响应**:
```json
{
  "code": 200,
  "message": "创建帖子成功",
  "data": {
    "id": 1,
    "title": "如何学习 Go 语言",
    "content": "我想学习 Go 语言，有什么好的建议吗？",
    "owner_id": 1,
    "topic_id": 1,
    "reply_count": 0,
    "up_votes": 0,
    "down_votes": 0,
    "created_at": "2025-12-31T10:00:00Z",
    "updated_at": "2025-12-31T10:00:00Z"
  }
}
```

**错误响应**:
```json
{
  "code": 400,
  "message": "请求参数错误: title 字段不能为空"
}
```

---

### 5.5 更新帖子

**接口地址**: `PUT /api/v1/posts/:id`

**认证要求**: 需要认证

**请求头**:
```
Authorization: Bearer <your-jwt-token>
Content-Type: application/json
```

**路径参数**:

| 参数 | 类型 | 必填 | 说明 | 示例 |
|------|------|------|------|------|
| id | number | 是 | 帖子 ID | 1 |

**请求参数**:

| 参数 | 类型 | 必填 | 说明 | 验证规则 | 示例 |
|------|------|------|------|----------|------|
| title | string | 否 | 帖子标题 | 1-1024 字符 | "如何学习 Go 语言" |
| content | string | 否 | 帖子内容 | 最多 1024 字符 | "我想学习 Go 语言..." |

**请求示例**:
```json
{
  "title": "如何学习 Go 语言（更新版）",
  "content": "我想学习 Go 语言，有什么好的建议吗？"
}
```

**成功响应**:
```json
{
  "code": 200,
  "message": "更新帖子成功",
  "data": {
    "id": 1,
    "title": "如何学习 Go 语言（更新版）",
    "content": "我想学习 Go 语言，有什么好的建议吗？",
    "owner_id": 1,
    "topic_id": 1,
    "reply_count": 5,
    "up_votes": 10,
    "down_votes": 0,
    "created_at": "2025-12-31T10:00:00Z",
    "updated_at": "2025-12-31T11:00:00Z"
  }
}
```

---

### 5.6 删除帖子

**接口地址**: `DELETE /api/v1/posts/:id`

**认证要求**: 需要认证

**请求头**:
```
Authorization: Bearer <your-jwt-token>
```

**路径参数**:

| 参数 | 类型 | 必填 | 说明 | 示例 |
|------|------|------|------|------|
| id | number | 是 | 帖子 ID | 1 |

**请求示例**:
```bash
DELETE /api/v1/posts/1
```

**成功响应**:
```json
{
  "code": 200,
  "message": "删除帖子成功",
  "data": null
}
```

**错误响应**:
```json
{
  "code": 400,
  "message": "无权删除此帖子"
}
```

---

## 6. 回复模块

### 6.1 获取帖子的所有回复

**接口地址**: `GET /api/v1/posts/:id/replies`

**认证要求**: 无需认证（公开接口）

**路径参数**:

| 参数 | 类型 | 必填 | 说明 | 示例 |
|------|------|------|------|------|
| id | number | 是 | 帖子 ID | 1 |

**请求示例**:
```bash
GET /api/v1/posts/1/replies
```

**成功响应**:
```json
{
  "code": 200,
  "message": "获取回复成功",
  "data": [
    {
      "id": 1,
      "content": "我建议从官方文档开始学习",
      "post_id": 1,
      "parent_id": null,
      "author_id": 2,
      "created_at": "2025-12-31T10:30:00Z",
      "updated_at": "2025-12-31T10:30:00Z",
      "author": {
        "id": 2,
        "username": "jane_doe",
        "email": "jane@example.com",
        "avatar": "",
        "bio": "",
        "up_votes": 20,
        "down_votes": 1,
        "created_at": "2025-12-31T09:00:00Z"
      },
      "replies": [
        {
          "id": 2,
          "content": "谢谢建议！",
          "post_id": 1,
          "parent_id": 1,
          "author_id": 1,
          "created_at": "2025-12-31T11:00:00Z",
          "updated_at": "2025-12-31T11:00:00Z",
          "author": {
            "id": 1,
            "username": "john_doe",
            "email": "john@example.com",
            "avatar": "",
            "bio": "",
            "up_votes": 15,
            "down_votes": 2,
            "created_at": "2025-12-31T10:00:00Z"
          },
          "replies": [],
          "up_votes": 0,
          "down_votes": 0
        }
      ],
      "up_votes": 5,
      "down_votes": 0
    }
  ]
}
```

---

### 6.2 创建回复

**接口地址**: `POST /api/v1/replies`

**认证要求**: 需要认证

**请求头**:
```
Authorization: Bearer <your-jwt-token>
Content-Type: application/json
```

**请求参数**:

| 参数 | 类型 | 必填 | 说明 | 验证规则 | 示例 |
|------|------|------|------|----------|------|
| content | string | 是 | 回复内容 | 1-1024 字符 | "我建议从官方文档开始学习" |
| post_id | number | 是 | 帖子 ID | 必须存在 | 1 |
| parent_id | number | 否 | 父回复 ID | 用于嵌套回复 | 1 |

**请求示例**:
```json
{
  "content": "我建议从官方文档开始学习",
  "post_id": 1
}
```

**成功响应**:
```json
{
  "code": 200,
  "message": "回复创建成功",
  "data": {
    "id": 1,
    "content": "我建议从官方文档开始学习",
    "post_id": 1,
    "parent_id": null,
    "author_id": 1,
    "created_at": "2025-12-31T10:30:00Z",
    "updated_at": "2025-12-31T10:30:00Z",
    "up_votes": 0,
    "down_votes": 0
  }
}
```

**错误响应**:
```json
{
  "code": 400,
  "message": "请求参数错误: content 字段不能为空"
}
```

---

### 6.3 创建嵌套回复

**接口地址**: `POST /api/v1/replies/:id`

**认证要求**: 需要认证

**请求头**:
```
Authorization: Bearer <your-jwt-token>
Content-Type: application/json
```

**路径参数**:

| 参数 | 类型 | 必填 | 说明 | 示例 |
|------|------|------|------|------|
| id | number | 是 | 父回复 ID | 1 |

**请求参数**:

| 参数 | 类型 | 必填 | 说明 | 验证规则 | 示例 |
|------|------|------|------|----------|------|
| content | string | 是 | 回复内容 | 1-1024 字符 | "谢谢建议！" |
| post_id | number | 是 | 帖子 ID | 必须存在 | 1 |

**请求示例**:
```json
{
  "content": "谢谢建议！",
  "post_id": 1
}
```

**成功响应**:
```json
{
  "code": 200,
  "message": "嵌套回复创建成功",
  "data": {
    "id": 2,
    "content": "谢谢建议！",
    "post_id": 1,
    "parent_id": 1,
    "author_id": 1,
    "created_at": "2025-12-31T11:00:00Z",
    "updated_at": "2025-12-31T11:00:00Z",
    "up_votes": 0,
    "down_votes": 0
  }
}
```

---

### 6.4 更新回复

**接口地址**: `PUT /api/v1/replies/:id`

**认证要求**: 需要认证

**请求头**:
```
Authorization: Bearer <your-jwt-token>
Content-Type: application/json
```

**路径参数**:

| 参数 | 类型 | 必填 | 说明 | 示例 |
|------|------|------|------|------|
| id | number | 是 | 回复 ID | 1 |

**请求参数**:

| 参数 | 类型 | 必填 | 说明 | 验证规则 | 示例 |
|------|------|------|------|----------|------|
| content | string | 是 | 回复内容 | 1-1024 字符 | "我建议从官方文档开始学习" |

**请求示例**:
```json
{
  "content": "我建议从官方文档开始学习，然后做一些小项目"
}
```

**成功响应**:
```json
{
  "code": 200,
  "message": "回复更新成功",
  "data": {
    "id": 1,
    "content": "我建议从官方文档开始学习，然后做一些小项目",
    "post_id": 1,
    "parent_id": null,
    "author_id": 1,
    "created_at": "2025-12-31T10:30:00Z",
    "updated_at": "2025-12-31T11:30:00Z",
    "up_votes": 5,
    "down_votes": 0
  }
}
```

**错误响应**:
```json
{
  "code": 400,
  "message": "无权更新此回复"
}
```

---

### 6.5 删除回复

**接口地址**: `DELETE /api/v1/replies/:id`

**认证要求**: 需要认证

**请求头**:
```
Authorization: Bearer <your-jwt-token>
```

**路径参数**:

| 参数 | 类型 | 必填 | 说明 | 示例 |
|------|------|------|------|------|
| id | number | 是 | 回复 ID | 1 |

**请求示例**:
```bash
DELETE /api/v1/replies/1
```

**成功响应**:
```json
{
  "code": 200,
  "message": "回复删除成功",
  "data": null
}
```

**错误响应**:
```json
{
  "code": 400,
  "message": "无权删除此回复"
}
```

---

## 7. 投票模块

### 7.1 创建投票

**接口地址**: `POST /api/v1/votes`

**认证要求**: 需要认证

**请求头**:
```
Authorization: Bearer <your-jwt-token>
Content-Type: application/json
```

**请求参数**:

| 参数 | 类型 | 必填 | 说明 | 验证规则 | 示例 |
|------|------|------|------|----------|------|
| target_id | number | 是 | 目标 ID | - | 1 |
| target_type | string | 是 | 目标类型 | post/user/reply | "post" |
| vote_type | string | 是 | 投票类型 | up/down | "up" |

**请求示例**:
```json
{
  "target_id": 1,
  "target_type": "post",
  "vote_type": "up"
}
```

**成功响应**:
```json
{
  "code": 200,
  "message": "投票成功",
  "data": {
    "id": 1,
    "target_id": 1,
    "target_type": "post",
    "vote_type": "up",
    "voter_id": 1,
    "created_at": "2025-12-31T10:30:00Z"
  }
}
```

**错误响应**:
```json
{
  "code": 400,
  "message": "您已经投过票了"
}
```

---

### 7.2 获取投票统计

**接口地址**: `GET /api/v1/votes/:targetId`

**认证要求**: 无需认证（公开接口）

**路径参数**:

| 参数 | 类型 | 必填 | 说明 | 示例 |
|------|------|------|------|------|
| targetId | number | 是 | 目标 ID | 1 |

**查询参数**:

| 参数 | 类型 | 必填 | 说明 | 示例 |
|------|------|------|------|------|
| type | string | 是 | 目标类型 | "post" |

**请求示例**:
```bash
GET /api/v1/votes/1?type=post
```

**成功响应**:
```json
{
  "code": 200,
  "message": "获取投票统计成功",
  "data": {
    "target_id": 1,
    "target_type": "post",
    "up_votes": 10,
    "down_votes": 2,
    "user_vote": "up"
  }
}
```

**注意**: `user_vote` 字段仅在用户已登录时返回，表示当前用户的投票状态（"up"、"down" 或空字符串表示未投票）。

---

### 7.3 取消投票

**接口地址**: `DELETE /api/v1/votes/:targetId`

**认证要求**: 需要认证

**请求头**:
```
Authorization: Bearer <your-jwt-token>
```

**路径参数**:

| 参数 | 类型 | 必填 | 说明 | 示例 |
|------|------|------|------|------|
| targetId | number | 是 | 目标 ID | 1 |

**查询参数**:

| 参数 | 类型 | 必填 | 说明 | 示例 |
|------|------|------|------|------|
| type | string | 是 | 目标类型 | "post" |

**请求示例**:
```bash
DELETE /api/v1/votes/1?type=post
```

**成功响应**:
```json
{
  "code": 200,
  "message": "取消投票成功",
  "data": null
}
```

**错误响应**:
```json
{
  "code": 400,
  "message": "未找到投票记录"
}
```

---

## 8. 健康检查

### 8.1 健康检查

**接口地址**: `GET /health`

**认证要求**: 无需认证

**请求示例**:
```bash
GET /health
```

**成功响应**:
```json
{
  "code": 200,
  "message": "服务运行正常",
  "data": null
}
```

---

## 9. 数据模型

### 9.1 用户模型 (User)

| 字段 | 类型 | 说明 |
|------|------|------|
| id | number | 用户 ID |
| username | string | 用户名（唯一，3-50 字符） |
| email | string | 邮箱地址（唯一） |
| password | string | 密码（加密存储，不返回） |
| avatar | string | 头像 URL |
| bio | string | 个人简介（最多 500 字符） |
| up_votes | number | 获得的赞成票数 |
| down_votes | number | 获得的反对票数 |
| created_at | string | 创建时间 |
| updated_at | string | 更新时间 |

### 9.2 话题模型 (Topic)

| 字段 | 类型 | 说明 |
|------|------|------|
| id | number | 话题 ID |
| name | string | 话题名称（唯一，1-100 字符） |
| description | string | 话题描述（最多 500 字符） |
| creator_id | number | 创建者 ID |
| created_at | string | 创建时间 |
| updated_at | string | 更新时间 |
| creator | User | 创建者信息 |
| posts | Post[] | 帖子列表 |
| post_count | number | 帖子数量 |

### 9.3 帖子模型 (Post)

| 字段 | 类型 | 说明 |
|------|------|------|
| id | number | 帖子 ID |
| title | string | 帖子标题（最多 1024 字符） |
| content | string | 帖子内容（最多 1024 字符） |
| owner_id | number | 作者 ID |
| topic_id | number | 所属话题 ID |
| reply_count | number | 回复数量 |
| up_votes | number | 赞成票数 |
| down_votes | number | 反对票数 |
| created_at | string | 创建时间 |
| updated_at | string | 更新时间 |
| author | User | 作者信息 |
| topic | Topic | 话题信息 |
| replies | Reply[] | 回复列表 |

### 9.4 回复模型 (Reply)

| 字段 | 类型 | 说明 |
|------|------|------|
| id | number | 回复 ID |
| content | string | 回复内容（最多 1000 字符） |
| post_id | number | 帖子 ID |
| author_id | number | 作者 ID |
| parent_id | number | 父回复 ID（null 表示顶级回复） |
| up_votes | number | 赞成票数 |
| down_votes | number | 反对票数 |
| created_at | string | 创建时间 |
| updated_at | string | 更新时间 |
| author | User | 作者信息 |
| post | Post | 帖子信息 |
| parent | Reply | 父回复信息 |
| replies | Reply[] | 子回复列表 |

### 9.5 投票模型 (Vote)

| 字段 | 类型 | 说明 |
|------|------|------|
| id | number | 投票 ID |
| voter_id | number | 投票者 ID |
| target_id | number | 目标 ID |
| target_type | string | 目标类型（post/user/reply） |
| vote_type | string | 投票类型（up/down） |
| created_at | string | 创建时间 |
| updated_at | string | 更新时间 |
| voter | User | 投票者信息 |

---

## 10. 通用规范

### 10.1 分页参数

所有支持分页的接口都使用以下参数：

| 参数 | 类型 | 默认值 | 说明 | 限制 |
|------|------|--------|------|------|
| page | number | 1 | 页码 | 最小值为 1 |
| page_size | number | 10 | 每页数量 | 1-100 |

### 10.2 排序参数

| 参数 | 类型 | 说明 |
|------|------|------|
| sort_by | string | 排序方式，可选值：time（按时间）、hot（按热度） |

### 10.3 错误处理

所有错误响应都遵循以下格式：

```json
{
  "code": <错误码>,
  "message": "<错误描述>"
}
```

常见错误码：
- `400`: 请求参数错误
- `401`: 未授权或 Token 无效
- `404`: 资源不存在
- `500`: 服务器内部错误

### 10.4 CORS 配置

当前 CORS 配置允许以下来源：
- `http://localhost:5173`（前端开发服务器）

允许的请求方法：
- POST
- GET
- OPTIONS
- PUT
- DELETE

允许的请求头：
- Content-Type
- Authorization

---

## 11. 集成指南

### 11.1 认证流程

1. **注册账号**
   - 调用 `POST /api/v1/auth/register` 创建账号
   - 保存返回的用户信息

2. **登录获取 Token**
   - 调用 `POST /api/v1/auth/login` 进行登录
   - 保存返回的 Token

3. **使用 Token 访问受保护接口**
   - 在请求头中添加 `Authorization: Bearer <token>`
   - Token 有效期为 24 小时，过期后需要重新登录

### 11.2 最佳实践

1. **Token 存储**
   - 将 Token 存储在安全的地方（如 localStorage 或 sessionStorage）
   - 建议使用 HttpOnly Cookie 存储 Token 以提高安全性

2. **错误处理**
   - 统一处理 401 错误，跳转到登录页面
   - 友好地展示错误信息给用户

3. **分页加载**
   - 使用分页参数控制数据加载量
   - 实现无限滚动或分页组件

4. **实时更新**
   - 投票后更新本地数据，减少不必要的请求
   - 使用乐观更新提升用户体验

### 11.3 常见问题

1. **Token 过期**
   - 前端需要监听 401 错误
   - 自动跳转到登录页面

2. **CORS 问题**
   - 确保前端地址在 CORS 白名单中
   - 检查请求头是否正确

3. **参数验证失败**
   - 检查请求参数是否符合验证规则
   - 参考文档中的验证规则说明

### 11.4 测试建议

1. **单元测试**
   - 测试各个 API 接口的正常流程
   - 测试错误场景（参数错误、权限不足等）

2. **集成测试**
   - 测试完整的业务流程（注册 -> 登录 -> 创建帖子 -> 回复 -> 投票）
   - 测试分页和排序功能

3. **性能测试**
   - 测试大量数据的加载性能
   - 测试并发请求的处理能力

---

## 12. 附录

### 12.1 API 版本历史

| 版本 | 日期 | 说明 |
|------|------|------|
| v1.0.0 | 2025-12-31 | 初始版本 |

### 12.2 联系方式

如有问题或建议，请联系开发团队。

### 12.3 更新日志

- 2025-12-31: 初始文档创建
- 包含用户、话题、帖子、回复、投票等完整模块
- 支持分页、排序、筛选等功能