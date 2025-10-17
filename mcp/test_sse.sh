#!/bin/bash
# MCP服务SSE模式测试脚本

BASE_URL="http://localhost:3000"

echo "=== 测试MCP服务 (SSE模式) ==="
echo
echo "注意: 请确保MCP服务已启动 (go run cmd/server/main.go -mode sse)"
echo

# 健康检查
echo "0. 健康检查..."
curl -s $BASE_URL/health | jq .
echo

# 1. 初始化
echo "1. 发送initialize请求..."
curl -s -X POST $BASE_URL/message \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}' | jq .
echo

# 2. 列出工具
echo "2. 发送tools/list请求..."
curl -s -X POST $BASE_URL/message \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}' | jq .
echo

# 3. 调用list_users工具
echo "3. 调用list_users工具..."
curl -s -X POST $BASE_URL/message \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"list_users","arguments":{}}}' | jq .
echo

# 4. 创建用户
echo "4. 调用create_user工具..."
curl -s -X POST $BASE_URL/message \
  -H "Content-Type: application/json" \
  -d '{
    "jsonrpc":"2.0",
    "id":4,
    "method":"tools/call",
    "params":{
      "name":"create_user",
      "arguments":{
        "name":"测试用户",
        "age":30,
        "email":"test@example.com",
        "phone":"13900139000",
        "address":"测试地址"
      }
    }
  }' | jq .
echo

# 5. 查询用户
echo "5. 调用get_user工具..."
curl -s -X POST $BASE_URL/message \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"get_user","arguments":{"name":"测试用户"}}}' | jq .
echo

# 6. 更新用户
echo "6. 调用update_user工具..."
curl -s -X POST $BASE_URL/message \
  -H "Content-Type: application/json" \
  -d '{
    "jsonrpc":"2.0",
    "id":6,
    "method":"tools/call",
    "params":{
      "name":"update_user",
      "arguments":{
        "name":"测试用户",
        "age":31,
        "email":"test_updated@example.com"
      }
    }
  }' | jq .
echo

# 7. 再次列出所有用户
echo "7. 再次调用list_users工具..."
curl -s -X POST $BASE_URL/message \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"list_users","arguments":{}}}' | jq .
echo

echo "=== 测试完成 ==="

