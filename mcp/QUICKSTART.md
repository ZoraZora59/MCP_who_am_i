# 快速入门指南

本指南将帮助你在 5 分钟内启动并测试 MCP 服务。

## 步骤 1: 启动 biz 服务

在新终端窗口中：

```bash
cd /Users/didi/CodeBase/GithubCode/MCP_who_am_i/biz
go run cmd/server/main.go
```

看到以下输出表示启动成功：
```
HTTP server listening on :8080
```

## 步骤 2: 编译 MCP 服务

在新终端窗口中：

```bash
cd /Users/didi/CodeBase/GithubCode/MCP_who_am_i/mcp
go build -o mcp-server cmd/server/main.go
```

## 步骤 3: 测试 MCP 服务

### 选项 A: SSE 模式测试（推荐用于快速测试）

1. 启动 SSE 服务器：
```bash
./mcp-server -mode sse
```

2. 在另一个终端运行测试脚本：
```bash
./test_sse.sh
```

你将看到完整的测试流程，包括创建、查询、更新用户等操作。

### 选项 B: stdio 模式测试

```bash
./test_stdio.sh
```

## 步骤 4: 配置 Claude Desktop（可选）

1. 复制配置示例：
```bash
cp claude_desktop_config.json.example claude_desktop_config.json
```

2. 编辑 `claude_desktop_config.json`，确保路径正确

3. 将配置内容复制到 Claude Desktop 配置文件：
   - macOS: `~/Library/Application Support/Claude/claude_desktop_config.json`

4. 重启 Claude Desktop

5. 在 Claude Desktop 中测试，例如：
   - "请列出所有用户"
   - "创建一个名叫李四的用户，年龄25岁"
   - "查询李四的信息"

## 验证测试

### 测试 biz 服务

```bash
curl http://localhost:8080/api/users
```

应该返回：
```json
{
  "data": [],
  "count": 0
}
```

### 测试 MCP 服务（SSE 模式）

```bash
# 启动服务
./mcp-server -mode sse &

# 健康检查
curl http://localhost:3000/health

# 初始化
curl -X POST http://localhost:3000/message \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}'

# 列出工具
curl -X POST http://localhost:3000/message \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}'
```

## 常见问题

### Q: biz 服务连接失败
**A:** 确保 biz 服务正在运行：`curl http://localhost:8080/api/users`

### Q: 端口被占用
**A:** 使用不同端口：`./mcp-server -mode sse -port 3001`

### Q: Claude Desktop 看不到工具
**A:** 
1. 检查配置文件路径是否正确
2. 确保 mcp-server 文件有执行权限：`chmod +x mcp-server`
3. 重启 Claude Desktop
4. 查看日志（mcp-server 的日志输出到 stderr）

## 下一步

- 阅读 [README.md](README.md) 了解完整功能
- 查看工具定义 [internal/tools/user_tools.go](internal/tools/user_tools.go)
- 了解 MCP 协议实现 [internal/server/mcp_server.go](internal/server/mcp_server.go)

## 清理

停止所有服务：
```bash
# 使用 Ctrl+C 或
pkill -f "mcp-server"
pkill -f "biz.*server"
```

