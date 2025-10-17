package tools

import (
	"encoding/json"
	"fmt"
	"mcp/internal/client"
)

// Tool 工具定义
type Tool struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	InputSchema map[string]interface{} `json:"inputSchema"`
}

// UserTools 用户工具集
type UserTools struct {
	bizClient *client.BizClient
}

// NewUserTools 创建用户工具集
func NewUserTools(bizClient *client.BizClient) *UserTools {
	return &UserTools{
		bizClient: bizClient,
	}
}

// GetTools 获取所有工具定义
func (t *UserTools) GetTools() []Tool {
	return []Tool{
		{
			Name:        "list_users",
			Description: "列出所有用户信息，返回用户列表和总数",
			InputSchema: map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
			},
		},
		{
			Name:        "get_user",
			Description: "根据用户姓名查询用户详细信息",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"name": map[string]interface{}{
						"type":        "string",
						"description": "用户姓名",
					},
				},
				"required": []string{"name"},
			},
		},
		{
			Name:        "create_user",
			Description: "创建新用户，需要提供用户信息",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"name": map[string]interface{}{
						"type":        "string",
						"description": "用户姓名（必填）",
					},
					"age": map[string]interface{}{
						"type":        "integer",
						"description": "用户年龄",
					},
					"email": map[string]interface{}{
						"type":        "string",
						"description": "用户邮箱",
					},
					"phone": map[string]interface{}{
						"type":        "string",
						"description": "用户电话",
					},
					"address": map[string]interface{}{
						"type":        "string",
						"description": "用户地址",
					},
				},
				"required": []string{"name"},
			},
		},
		{
			Name:        "update_user",
			Description: "更新现有用户的信息",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"name": map[string]interface{}{
						"type":        "string",
						"description": "用户姓名（必填，用于识别要更新的用户）",
					},
					"age": map[string]interface{}{
						"type":        "integer",
						"description": "用户年龄",
					},
					"email": map[string]interface{}{
						"type":        "string",
						"description": "用户邮箱",
					},
					"phone": map[string]interface{}{
						"type":        "string",
						"description": "用户电话",
					},
					"address": map[string]interface{}{
						"type":        "string",
						"description": "用户地址",
					},
				},
				"required": []string{"name"},
			},
		},
	}
}

// CallTool 执行工具调用
func (t *UserTools) CallTool(name string, arguments map[string]interface{}) (interface{}, error) {
	switch name {
	case "list_users":
		return t.listUsers()
	case "get_user":
		return t.getUser(arguments)
	case "create_user":
		return t.createUser(arguments)
	case "update_user":
		return t.updateUser(arguments)
	default:
		return nil, fmt.Errorf("未知的工具: %s", name)
	}
}

func (t *UserTools) listUsers() (interface{}, error) {
	users, count, err := t.bizClient.ListUsers()
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"users": users,
		"count": count,
	}, nil
}

func (t *UserTools) getUser(arguments map[string]interface{}) (interface{}, error) {
	name, ok := arguments["name"].(string)
	if !ok {
		return nil, fmt.Errorf("缺少必需参数: name")
	}

	user, err := t.bizClient.GetUser(name)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (t *UserTools) createUser(arguments map[string]interface{}) (interface{}, error) {
	// 将map转换为User结构
	jsonData, err := json.Marshal(arguments)
	if err != nil {
		return nil, fmt.Errorf("参数格式错误: %w", err)
	}

	var user client.User
	if err := json.Unmarshal(jsonData, &user); err != nil {
		return nil, fmt.Errorf("参数格式错误: %w", err)
	}

	if user.Name == "" {
		return nil, fmt.Errorf("缺少必需参数: name")
	}

	createdUser, err := t.bizClient.CreateUser(user)
	if err != nil {
		return nil, err
	}

	return createdUser, nil
}

func (t *UserTools) updateUser(arguments map[string]interface{}) (interface{}, error) {
	name, ok := arguments["name"].(string)
	if !ok {
		return nil, fmt.Errorf("缺少必需参数: name")
	}

	// 将map转换为User结构
	jsonData, err := json.Marshal(arguments)
	if err != nil {
		return nil, fmt.Errorf("参数格式错误: %w", err)
	}

	var user client.User
	if err := json.Unmarshal(jsonData, &user); err != nil {
		return nil, fmt.Errorf("参数格式错误: %w", err)
	}

	updatedUser, err := t.bizClient.UpdateUser(name, user)
	if err != nil {
		return nil, err
	}

	return updatedUser, nil
}
