package handler

import (
	"biz/internal/model"
	"biz/internal/storage"
	"net/http"

	"github.com/gin-gonic/gin"
)

// UserHandler 用户处理器
type UserHandler struct {
	storage storage.UserStorage
}

// NewUserHandler 创建新的用户处理器
func NewUserHandler(storage storage.UserStorage) *UserHandler {
	return &UserHandler{
		storage: storage,
	}
}

// GetUser 根据姓名查询用户信息
// GET /api/users/:name
func (h *UserHandler) GetUser(c *gin.Context) {
	name := c.Param("name")
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "姓名不能为空",
		})
		return
	}

	user, err := h.storage.GetByName(name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": user,
	})
}

// CreateUser 创建用户
// POST /api/users
func (h *UserHandler) CreateUser(c *gin.Context) {
	var user model.User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求参数错误: " + err.Error(),
		})
		return
	}

	if err := h.storage.Create(&user); err != nil {
		c.JSON(http.StatusConflict, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "用户创建成功",
		"data":    user,
	})
}

// UpdateUser 更新用户信息
// PUT /api/users/:name
func (h *UserHandler) UpdateUser(c *gin.Context) {
	name := c.Param("name")
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "姓名不能为空",
		})
		return
	}

	var user model.User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求参数错误: " + err.Error(),
		})
		return
	}

	// 确保URL中的name和body中的name一致
	user.Name = name

	if err := h.storage.Update(&user); err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "用户更新成功",
		"data":    user,
	})
}

// ListUsers 列出所有用户
// GET /api/users
func (h *UserHandler) ListUsers(c *gin.Context) {
	users := h.storage.List()
	c.JSON(http.StatusOK, gin.H{
		"data":  users,
		"count": len(users),
	})
}
