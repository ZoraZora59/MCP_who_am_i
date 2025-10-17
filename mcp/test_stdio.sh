#!/bin/bash
# MCP服务stdio模式测试脚本

echo "=== 测试MCP服务 (stdio模式) ==="
echo

# 1. 初始化
echo "1. 发送initialize请求..."
echo '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}' | ./mcp-server -mode stdio
echo

# 2. 列出工具
echo "2. 发送tools/list请求..."
echo '{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}' | ./mcp-server -mode stdio
echo

# 3. 调用list_users工具
echo "3. 调用list_users工具..."
echo '{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"list_users","arguments":{}}}' | ./mcp-server -mode stdio
echo

echo "=== 测试完成 ==="

