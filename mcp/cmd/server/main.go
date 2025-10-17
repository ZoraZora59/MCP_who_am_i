package main

import (
	"flag"
	"log"
	"mcp/internal/client"
	"mcp/internal/server"
	"mcp/internal/tools"
	"os"
	"strconv"
)

func main() {
	// 命令行参数
	mode := flag.String("mode", getEnv("MCP_MODE", "stdio"), "运行模式: stdio 或 sse")
	port := flag.Int("port", getEnvInt("MCP_PORT", 3000), "SSE模式下的监听端口")
	bizURL := flag.String("biz-url", getEnv("BIZ_URL", "http://localhost:8080"), "biz服务的URL")
	flag.Parse()

	// 设置日志输出到stderr，避免干扰stdio通信
	log.SetOutput(os.Stderr)
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)

	// 初始化biz客户端
	bizClient := client.NewBizClient(*bizURL)
	log.Printf("初始化biz客户端, URL: %s", *bizURL)

	// 初始化用户工具
	userTools := tools.NewUserTools(bizClient)
	log.Printf("初始化用户工具")

	// 创建MCP服务器
	mcpServer := server.NewMCPServer(userTools)
	log.Printf("创建MCP服务器")

	// 根据模式启动服务器
	switch *mode {
	case "stdio":
		log.Println("启动stdio模式")
		if err := mcpServer.RunStdio(); err != nil {
			log.Fatalf("stdio模式运行失败: %v", err)
		}
	case "sse":
		log.Printf("启动SSE模式, 端口: %d", *port)
		if err := mcpServer.RunSSE(*port); err != nil {
			log.Fatalf("SSE模式运行失败: %v", err)
		}
	default:
		log.Fatalf("未知的运行模式: %s, 支持的模式: stdio, sse", *mode)
	}
}

// getEnv 获取环境变量，如果不存在则返回默认值
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvInt 获取整型环境变量，如果不存在或解析失败则返回默认值
func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}
