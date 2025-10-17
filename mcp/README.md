# 用户管理 MCP 服务

基于 Model Context Protocol (MCP) 的用户管理服务，将 biz 服务的用户管理功能封装为 MCP 工具，让大模型能够调用。

## 功能特性

- ✅ 支持 stdio 模式（适用于 Claude Desktop 等客户端）
- ✅ 支持 SSE 模式（适用于 HTTP 服务器场景）
- ✅ 提供 4 个用户管理工具
- ✅ 完整的错误处理
- ✅ JSON-RPC 2.0 协议

## 提供的工具

### 1. list_users
列出所有用户信息，返回用户列表和总数。

**参数**: 无

**返回示例**:
```json
{
  "users": [
    {
      "name": "张三",
      "age": 25,
      "email": "zhangsan@example.com",
      "phone": "13800138000",
      "address": "北京市朝阳区",
      "created_at": "2025-10-17T10:00:00Z",
      "updated_at": "2025-10-17T10:00:00Z"
    }
  ],
  "count": 1
}
```

### 2. get_user
根据用户姓名查询用户详细信息。

**参数**:
- `name` (string, 必填): 用户姓名

**返回示例**:
```json
{
  "name": "张三",
  "age": 25,
  "email": "zhangsan@example.com",
  "phone": "13800138000",
  "address": "北京市朝阳区",
  "created_at": "2025-10-17T10:00:00Z",
  "updated_at": "2025-10-17T10:00:00Z"
}
```

### 3. create_user
创建新用户。

**参数**:
- `name` (string, 必填): 用户姓名
- `age` (integer, 可选): 用户年龄
- `email` (string, 可选): 用户邮箱
- `phone` (string, 可选): 用户电话
- `address` (string, 可选): 用户地址

**返回示例**:
```json
{
  "name": "张三",
  "age": 25,
  "email": "zhangsan@example.com",
  "phone": "13800138000",
  "address": "北京市朝阳区",
  "created_at": "2025-10-17T10:00:00Z",
  "updated_at": "2025-10-17T10:00:00Z"
}
```

### 4. update_user
更新现有用户的信息。

**参数**:
- `name` (string, 必填): 用户姓名（用于识别要更新的用户）
- `age` (integer, 可选): 用户年龄
- `email` (string, 可选): 用户邮箱
- `phone` (string, 可选): 用户电话
- `address` (string, 可选): 用户地址

**返回示例**:
```json
{
  "name": "张三",
  "age": 26,
  "email": "zhangsan_new@example.com",
  "phone": "13900139000",
  "address": "上海市浦东新区",
  "created_at": "2025-10-17T10:00:00Z",
  "updated_at": "2025-10-17T10:05:00Z"
}
```

## 快速开始

### 前置条件

1. Go 1.21 或更高版本
2. biz 服务已启动（默认端口 8080）

### 安装依赖

```bash
cd /Users/didi/CodeBase/GithubCode/MCP_who_am_i/mcp
go mod download
```

### 启动 biz 服务

在启动 MCP 服务之前，确保 biz 服务已运行：

```bash
cd /Users/didi/CodeBase/GithubCode/MCP_who_am_i/biz
go run cmd/server/main.go
```

## 运行模式

### 1. stdio 模式（推荐用于 Claude Desktop）

stdio 模式通过标准输入输出进行通信，适合与 Claude Desktop 等客户端集成。

**启动命令**:
```bash
cd /Users/didi/CodeBase/GithubCode/MCP_who_am_i/mcp
go run cmd/server/main.go -mode stdio
```

或编译后运行：
```bash
go build -o mcp-server cmd/server/main.go
./mcp-server -mode stdio
```

**配置 Claude Desktop**:

编辑 Claude Desktop 配置文件（通常在 `~/Library/Application Support/Claude/claude_desktop_config.json`）：

```json
{
  "mcpServers": {
    "user-management": {
      "command": "/Users/didi/CodeBase/GithubCode/MCP_who_am_i/mcp/mcp-server",
      "args": ["-mode", "stdio"],
      "env": {}
    }
  }
}
```

### 2. SSE 模式（HTTP 服务器）

SSE 模式启动一个 HTTP 服务器，适合通过网络调用。

**启动命令**:
```bash
cd /Users/didi/CodeBase/GithubCode/MCP_who_am_i/mcp
go run cmd/server/main.go -mode sse -port 3000
```

**端点说明**:
- `GET /sse` - SSE 连接端点
- `POST /message` - 发送 JSON-RPC 消息
- `GET /health` - 健康检查

**测试示例**:

初始化：
```bash
curl -X POST http://localhost:3000/message \
  -H "Content-Type: application/json" \
  -d '{
    "jsonrpc": "2.0",
    "id": 1,
    "method": "initialize",
    "params": {}
  }'
```

列出工具：
```bash
curl -X POST http://localhost:3000/message \
  -H "Content-Type: application/json" \
  -d '{
    "jsonrpc": "2.0",
    "id": 2,
    "method": "tools/list",
    "params": {}
  }'
```

调用工具：
```bash
curl -X POST http://localhost:3000/message \
  -H "Content-Type: application/json" \
  -d '{
    "jsonrpc": "2.0",
    "id": 3,
    "method": "tools/call",
    "params": {
      "name": "list_users",
      "arguments": {}
    }
  }'
```

## 配置选项

### 命令行参数

- `-mode`: 运行模式，可选值: `stdio`（默认）或 `sse`
- `-port`: SSE 模式下的监听端口，默认 3000
- `-biz-url`: biz 服务的 URL，默认 `http://localhost:8080`

### 环境变量

也可以通过环境变量进行配置（优先级低于命令行参数）：

- `MCP_MODE`: 运行模式
- `MCP_PORT`: SSE 模式端口
- `BIZ_URL`: biz 服务 URL

### 配置示例

**命令行**:
```bash
# 使用自定义 biz 服务地址
go run cmd/server/main.go -mode stdio -biz-url http://192.168.1.100:8080

# SSE 模式使用自定义端口
go run cmd/server/main.go -mode sse -port 8000
```

**环境变量**:
```bash
# 设置环境变量
export BIZ_URL=http://192.168.1.100:8080
export MCP_MODE=sse
export MCP_PORT=8000

# 运行
./mcp-server
```

**Claude Desktop 配置中使用环境变量**:
```json
{
  "mcpServers": {
    "user-management": {
      "command": "/path/to/mcp-server",
      "args": ["-mode", "stdio"],
      "env": {
        "BIZ_URL": "http://localhost:8080"
      }
    }
  }
}
```

## 项目结构

```
mcp/
├── cmd/
│   └── server/
│       └── main.go                 # 主程序入口
├── internal/
│   ├── client/
│   │   └── biz_client.go          # biz 服务 HTTP 客户端
│   ├── server/
│   │   └── mcp_server.go          # MCP 协议服务器实现
│   └── tools/
│       └── user_tools.go          # 用户工具定义和实现
├── go.mod                          # Go 模块定义
├── go.sum                          # 依赖锁文件
└── README.md                       # 使用说明
```

## MCP 协议说明

本服务实现了 MCP (Model Context Protocol) 协议，基于 JSON-RPC 2.0 标准。

### 支持的方法

1. **initialize** - 初始化握手
2. **tools/list** - 获取可用工具列表
3. **tools/call** - 调用指定工具
4. **ping** - 健康检查

### JSON-RPC 消息格式

**请求**:
```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "get_user",
    "arguments": {
      "name": "张三"
    }
  }
}
```

**响应**:
```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "result": {
    "content": [
      {
        "type": "text",
        "text": "{\"name\":\"张三\",\"age\":25,...}"
      }
    ]
  }
}
```

## 测试

### stdio 模式测试

```bash
# 启动服务
go run cmd/server/main.go -mode stdio

# 在另一个终端发送测试请求
echo '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}' | ./mcp-server -mode stdio
```

### SSE 模式测试

参见上面 SSE 模式的测试示例。

## 日志

日志输出到 stderr，避免干扰 stdio 模式的通信。

## 注意事项

1. 确保 biz 服务在 MCP 服务启动前已经运行
2. stdio 模式下，所有日志输出到 stderr
3. SSE 模式支持跨域访问 (CORS)
4. 工具调用错误会返回 JSON-RPC 错误响应

## 故障排查

### biz 服务连接失败

**错误**: `请求失败: dial tcp: connection refused`

**解决方法**:
1. 检查 biz 服务是否运行：`curl http://localhost:8080/api/users`
2. 确认 biz 服务端口是否正确
3. 使用 `-biz-url` 参数指定正确的 URL

### Claude Desktop 无法识别工具

**解决方法**:
1. 检查配置文件路径是否正确
2. 重启 Claude Desktop
3. 查看日志输出（stderr）确认服务是否正常启动

## 技术栈

- **Go 1.21+**
- **MCP 协议** (JSON-RPC 2.0)
- **标准库**: net/http, encoding/json
- **依赖**: github.com/google/uuid

## 许可

MIT License

