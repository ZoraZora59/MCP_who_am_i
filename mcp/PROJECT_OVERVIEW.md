# MCP 服务项目总览

## 项目简介

本项目实现了一个基于 Model Context Protocol (MCP) 的用户管理服务，将现有的 biz 服务封装为 MCP 工具，使大模型（如 Claude）能够通过标准化接口调用用户管理功能。

## 核心特性

- ✅ **双模式支持**: stdio 和 SSE 两种通信模式
- ✅ **完整工具集**: 4 个用户管理工具（列表、查询、创建、更新）
- ✅ **标准协议**: 基于 JSON-RPC 2.0 的 MCP 协议实现
- ✅ **灵活配置**: 支持命令行参数和环境变量
- ✅ **错误处理**: 完善的错误处理和日志记录
- ✅ **易于集成**: 可直接集成到 Claude Desktop

## 架构设计

```
┌─────────────────┐
│  Claude/LLM     │
└────────┬────────┘
         │ MCP Protocol (JSON-RPC 2.0)
         │
┌────────▼────────┐
│  MCP Server     │
│  ┌───────────┐  │
│  │  Tools    │  │ - list_users
│  │  Layer    │  │ - get_user
│  │           │  │ - create_user
│  └─────┬─────┘  │ - update_user
│        │        │
│  ┌─────▼─────┐  │
│  │ HTTP      │  │
│  │ Client    │  │
│  └───────────┘  │
└────────┬────────┘
         │ HTTP REST API
         │
┌────────▼────────┐
│  Biz Service    │
│  (Port 8080)    │
└─────────────────┘
```

## 文件结构

```
mcp/
├── cmd/server/main.go              # 主程序入口 (~70 行)
│   - 命令行参数解析
│   - 环境变量支持
│   - 模式选择和启动
│
├── internal/
│   ├── client/biz_client.go       # HTTP 客户端 (~170 行)
│   │   - 与 biz 服务通信
│   │   - 4 个 HTTP 方法实现
│   │   - 错误处理
│   │
│   ├── server/mcp_server.go       # MCP 服务器 (~250 行)
│   │   - JSON-RPC 2.0 协议实现
│   │   - stdio 和 SSE 模式
│   │   - 请求路由和处理
│   │
│   └── tools/user_tools.go        # 工具定义 (~170 行)
│       - 工具元数据定义
│       - 工具调用实现
│       - 参数验证
│
├── README.md                       # 完整文档
├── QUICKSTART.md                   # 快速入门
├── PROJECT_OVERVIEW.md             # 本文件
├── claude_desktop_config.json.example  # 配置示例
├── test_stdio.sh                   # stdio 测试脚本
├── test_sse.sh                     # SSE 测试脚本
├── go.mod                          # Go 模块定义
└── go.sum                          # 依赖锁文件
```

## 技术实现

### 1. MCP 协议实现

基于 JSON-RPC 2.0 标准，实现了以下核心方法：

- `initialize`: 初始化握手，返回服务器能力
- `tools/list`: 返回可用工具列表及其 JSON Schema
- `tools/call`: 执行工具调用，返回结果
- `ping`: 健康检查

### 2. 通信模式

#### stdio 模式
- 通过标准输入输出通信
- 适合 Claude Desktop 等客户端
- 日志输出到 stderr，不干扰通信

#### SSE 模式
- HTTP 服务器 + Server-Sent Events
- 适合网络场景和测试
- 提供独立的消息端点和健康检查

### 3. 工具定义

每个工具包含：
- **name**: 工具唯一标识
- **description**: 中文描述，帮助大模型理解功能
- **inputSchema**: JSON Schema 定义，描述参数结构

### 4. HTTP 客户端

- 使用标准库 `net/http`
- 超时控制（10 秒）
- 完整的错误处理
- JSON 序列化/反序列化

## 使用流程

### 典型调用流程

1. **初始化**
   ```json
   {"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}
   ```

2. **获取工具列表**
   ```json
   {"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}
   ```

3. **调用工具**
   ```json
   {
     "jsonrpc":"2.0",
     "id":3,
     "method":"tools/call",
     "params":{
       "name":"create_user",
       "arguments":{"name":"张三","age":25}
     }
   }
   ```

### Claude Desktop 集成

1. 编译二进制文件
2. 配置 `claude_desktop_config.json`
3. 重启 Claude Desktop
4. 直接用自然语言操作用户数据

示例对话：
```
用户: "创建一个叫李四的用户，年龄30岁"
Claude: [调用 create_user 工具]
Claude: "已成功创建用户李四，年龄30岁"

用户: "查询李四的信息"
Claude: [调用 get_user 工具]
Claude: "用户李四的信息如下：..."
```

## 配置说明

### 环境变量优先级

```
命令行参数 > 环境变量 > 默认值
```

### 默认配置

- 模式: stdio
- 端口: 3000 (SSE 模式)
- biz URL: http://localhost:8080

### 灵活配置

```bash
# 方式1: 命令行参数
./mcp-server -mode sse -port 8000 -biz-url http://remote:8080

# 方式2: 环境变量
export MCP_MODE=sse
export MCP_PORT=8000
export BIZ_URL=http://remote:8080
./mcp-server

# 方式3: Claude Desktop 配置
{
  "env": {
    "BIZ_URL": "http://localhost:8080"
  }
}
```

## 测试方式

### 1. 自动化测试脚本

- `test_stdio.sh`: 测试 stdio 模式
- `test_sse.sh`: 测试 SSE 模式（包含完整流程）

### 2. 手动测试

**SSE 模式**:
```bash
# 启动服务
./mcp-server -mode sse

# 测试
curl -X POST http://localhost:3000/message \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}'
```

**stdio 模式**:
```bash
echo '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}' | ./mcp-server
```

## 依赖关系

### 外部依赖
- `github.com/google/uuid v1.6.0`: UUID 生成（用于 SSE 会话）

### 标准库
- `net/http`: HTTP 服务器和客户端
- `encoding/json`: JSON 序列化
- `bufio`: stdio 模式的流处理
- `flag`: 命令行参数解析

## 性能特性

- **并发安全**: 使用 `sync.RWMutex` 保护共享状态
- **超时控制**: HTTP 请求 10 秒超时
- **大缓冲区**: stdio 模式支持 1MB 消息
- **流式处理**: SSE 模式支持实时通信

## 扩展性

### 添加新工具

1. 在 `biz_client.go` 添加 HTTP 方法
2. 在 `user_tools.go` 定义工具元数据和实现
3. 更新文档

### 支持其他服务

复制 `internal/client` 和 `internal/tools`，实现新的客户端和工具集

## 生产部署建议

1. **日志**: 使用结构化日志库（如 zap）
2. **监控**: 添加 metrics 和 tracing
3. **安全**: 添加认证和授权
4. **容错**: 实现重试和熔断机制
5. **配置**: 使用配置中心统一管理
6. **容器化**: 提供 Dockerfile

## 相关资源

- [MCP 官方文档](https://modelcontextprotocol.io/)
- [JSON-RPC 2.0 规范](https://www.jsonrpc.org/specification)
- [Claude Desktop](https://claude.ai/download)

## 开发者指南

### 本地开发

```bash
# 安装依赖
go mod download

# 格式化代码
gofmt -w .

# 编译
go build -o mcp-server cmd/server/main.go

# 运行测试
./test_sse.sh
```

### 代码风格

- 遵循 Go 标准代码风格
- 使用 gofmt 格式化
- 添加必要的注释
- 函数保持简洁（< 100 行）

## 许可

MIT License

