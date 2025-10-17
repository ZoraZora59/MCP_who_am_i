# 用户信息管理系统

基于内存的用户信息管理系统，提供RESTful API接口。

## 功能特性

- 内存存储，并发安全
- 根据姓名查询用户信息
- 创建和更新用户信息
- 列出所有用户

## 快速开始

### 启动服务

```bash
cd /Users/didi/CodeBase/GithubCode/MCP_who_am_i/biz
go run cmd/server/main.go
```

服务将在 `http://localhost:8080` 启动

## API 接口

### 1. 创建用户

**请求**
```bash
POST /api/users
Content-Type: application/json

{
  "name": "张三",
  "age": 25,
  "email": "zhangsan@example.com",
  "phone": "13800138000",
  "address": "北京市朝阳区"
}
```

**响应**
```json
{
  "message": "用户创建成功",
  "data": {
    "name": "张三",
    "age": 25,
    "email": "zhangsan@example.com",
    "phone": "13800138000",
    "address": "北京市朝阳区",
    "created_at": "2025-10-17T10:00:00Z",
    "updated_at": "2025-10-17T10:00:00Z"
  }
}
```

### 2. 根据姓名查询用户

**请求**
```bash
GET /api/users/张三
```

**响应**
```json
{
  "data": {
    "name": "张三",
    "age": 25,
    "email": "zhangsan@example.com",
    "phone": "13800138000",
    "address": "北京市朝阳区",
    "created_at": "2025-10-17T10:00:00Z",
    "updated_at": "2025-10-17T10:00:00Z"
  }
}
```

### 3. 更新用户信息

**请求**
```bash
PUT /api/users/张三
Content-Type: application/json

{
  "age": 26,
  "email": "zhangsan_new@example.com",
  "phone": "13900139000",
  "address": "上海市浦东新区"
}
```

**响应**
```json
{
  "message": "用户更新成功",
  "data": {
    "name": "张三",
    "age": 26,
    "email": "zhangsan_new@example.com",
    "phone": "13900139000",
    "address": "上海市浦东新区",
    "created_at": "2025-10-17T10:00:00Z",
    "updated_at": "2025-10-17T10:05:00Z"
  }
}
```

### 4. 列出所有用户

**请求**
```bash
GET /api/users
```

**响应**
```json
{
  "data": [
    {
      "name": "张三",
      "age": 26,
      "email": "zhangsan_new@example.com",
      "phone": "13900139000",
      "address": "上海市浦东新区",
      "created_at": "2025-10-17T10:00:00Z",
      "updated_at": "2025-10-17T10:05:00Z"
    }
  ],
  "count": 1
}
```

## 测试示例

使用curl测试：

```bash
# 创建用户
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "张三",
    "age": 25,
    "email": "zhangsan@example.com",
    "phone": "13800138000",
    "address": "北京市朝阳区"
  }'

# 查询用户
curl http://localhost:8080/api/users/张三

# 更新用户
curl -X PUT http://localhost:8080/api/users/张三 \
  -H "Content-Type: application/json" \
  -d '{
    "age": 26,
    "email": "zhangsan_new@example.com",
    "phone": "13900139000",
    "address": "上海市浦东新区"
  }'

# 列出所有用户
curl http://localhost:8080/api/users
```

## 项目结构

```
biz/
├── cmd/
│   └── server/
│       └── main.go          # 主程序入口
├── internal/
│   ├── model/
│   │   └── user.go          # 用户数据模型
│   ├── storage/
│   │   └── user_storage.go  # 内存存储实现
│   └── handler/
│       └── user_handler.go  # HTTP处理器
├── go.mod
├── go.sum
└── README.md
```

## 技术实现

- **Web框架**: Gin
- **存储**: 内存Map + sync.RWMutex 实现并发安全
- **API风格**: RESTful
- **数据格式**: JSON

