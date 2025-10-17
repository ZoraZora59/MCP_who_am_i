package server

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mcp/internal/tools"
	"net/http"
	"os"
	"sync"

	"github.com/google/uuid"
)

// JSONRPCRequest JSON-RPC 2.0 请求
type JSONRPCRequest struct {
	JSONRPC string                 `json:"jsonrpc"`
	ID      interface{}            `json:"id,omitempty"`
	Method  string                 `json:"method"`
	Params  map[string]interface{} `json:"params,omitempty"`
}

// JSONRPCResponse JSON-RPC 2.0 响应
type JSONRPCResponse struct {
	JSONRPC string        `json:"jsonrpc"`
	ID      interface{}   `json:"id,omitempty"`
	Result  interface{}   `json:"result,omitempty"`
	Error   *JSONRPCError `json:"error,omitempty"`
}

// JSONRPCError JSON-RPC 2.0 错误
type JSONRPCError struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// MCPServer MCP服务器
type MCPServer struct {
	userTools   *tools.UserTools
	initialized bool
	mu          sync.RWMutex
}

// NewMCPServer 创建MCP服务器
func NewMCPServer(userTools *tools.UserTools) *MCPServer {
	return &MCPServer{
		userTools: userTools,
	}
}

// HandleRequest 处理JSON-RPC请求
func (s *MCPServer) HandleRequest(req JSONRPCRequest) JSONRPCResponse {
	switch req.Method {
	case "initialize":
		return s.handleInitialize(req)
	case "tools/list":
		return s.handleToolsList(req)
	case "tools/call":
		return s.handleToolsCall(req)
	case "ping":
		return s.handlePing(req)
	default:
		return JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &JSONRPCError{
				Code:    -32601,
				Message: fmt.Sprintf("未知的方法: %s", req.Method),
			},
		}
	}
}

// handleInitialize 处理初始化请求
func (s *MCPServer) handleInitialize(req JSONRPCRequest) JSONRPCResponse {
	s.mu.Lock()
	s.initialized = true
	s.mu.Unlock()

	return JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result: map[string]interface{}{
			"protocolVersion": "2024-11-05",
			"capabilities": map[string]interface{}{
				"tools": map[string]interface{}{},
			},
			"serverInfo": map[string]interface{}{
				"name":    "user-management-mcp",
				"version": "1.0.0",
			},
		},
	}
}

// handleToolsList 处理工具列表请求
func (s *MCPServer) handleToolsList(req JSONRPCRequest) JSONRPCResponse {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if !s.initialized {
		return JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &JSONRPCError{
				Code:    -32002,
				Message: "服务器未初始化",
			},
		}
	}

	toolsList := s.userTools.GetTools()
	return JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result: map[string]interface{}{
			"tools": toolsList,
		},
	}
}

// handleToolsCall 处理工具调用请求
func (s *MCPServer) handleToolsCall(req JSONRPCRequest) JSONRPCResponse {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if !s.initialized {
		return JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &JSONRPCError{
				Code:    -32002,
				Message: "服务器未初始化",
			},
		}
	}

	// 获取工具名称
	name, ok := req.Params["name"].(string)
	if !ok {
		return JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &JSONRPCError{
				Code:    -32602,
				Message: "缺少工具名称参数",
			},
		}
	}

	// 获取工具参数
	arguments, _ := req.Params["arguments"].(map[string]interface{})

	// 调用工具
	result, err := s.userTools.CallTool(name, arguments)
	if err != nil {
		return JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &JSONRPCError{
				Code:    -32000,
				Message: err.Error(),
			},
		}
	}

	// 将结果转换为JSON字符串
	resultJSON, err := json.Marshal(result)
	if err != nil {
		return JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &JSONRPCError{
				Code:    -32000,
				Message: fmt.Sprintf("序列化结果失败: %v", err),
			},
		}
	}

	return JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result: map[string]interface{}{
			"content": []map[string]interface{}{
				{
					"type": "text",
					"text": string(resultJSON),
				},
			},
		},
	}
}

// handlePing 处理ping请求
func (s *MCPServer) handlePing(req JSONRPCRequest) JSONRPCResponse {
	return JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result: map[string]interface{}{
			"status": "ok",
		},
	}
}

// RunStdio 运行stdio模式
func (s *MCPServer) RunStdio() error {
	log.Println("MCP服务器启动 (stdio模式)")

	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024) // 增加缓冲区大小

	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		var req JSONRPCRequest
		if err := json.Unmarshal(line, &req); err != nil {
			log.Printf("解析请求失败: %v, 原始数据: %s", err, string(line))
			continue
		}

		log.Printf("收到请求: method=%s, id=%v", req.Method, req.ID)

		resp := s.HandleRequest(req)

		respJSON, err := json.Marshal(resp)
		if err != nil {
			log.Printf("序列化响应失败: %v", err)
			continue
		}

		fmt.Println(string(respJSON))
		log.Printf("发送响应: %s", string(respJSON))
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("读取stdin失败: %w", err)
	}

	return nil
}

// RunSSE 运行SSE模式
func (s *MCPServer) RunSSE(port int) error {
	log.Printf("MCP服务器启动 (SSE模式), 端口: %d", port)

	http.HandleFunc("/sse", s.handleSSE)
	http.HandleFunc("/message", s.handleMessage)
	http.HandleFunc("/health", s.handleHealth)

	return http.ListenAndServe(fmt.Sprintf(":%d", port), nil)
}

// handleSSE 处理SSE连接
func (s *MCPServer) handleSSE(w http.ResponseWriter, r *http.Request) {
	// 设置SSE响应头
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "不支持流式传输", http.StatusInternalServerError)
		return
	}

	// 发送连接建立消息
	sessionID := uuid.New().String()
	fmt.Fprintf(w, "event: connected\n")
	fmt.Fprintf(w, "data: {\"sessionId\":\"%s\"}\n\n", sessionID)
	flusher.Flush()

	log.Printf("SSE连接建立: sessionId=%s", sessionID)

	// 保持连接
	<-r.Context().Done()
	log.Printf("SSE连接关闭: sessionId=%s", sessionID)
}

// handleMessage 处理消息请求
func (s *MCPServer) handleMessage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "只支持POST方法", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "读取请求体失败", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var req JSONRPCRequest
	if err := json.Unmarshal(body, &req); err != nil {
		http.Error(w, "解析请求失败", http.StatusBadRequest)
		return
	}

	log.Printf("收到消息请求: method=%s, id=%v", req.Method, req.ID)

	resp := s.HandleRequest(req)

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Printf("编码响应失败: %v", err)
	}
}

// handleHealth 处理健康检查
func (s *MCPServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":      "ok",
		"initialized": s.initialized,
	})
}
