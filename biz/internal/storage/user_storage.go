package storage

import (
	"biz/internal/model"
	"fmt"
	"sync"
	"time"
)

// UserStorage 用户信息存储接口
type UserStorage interface {
	// GetByName 根据姓名查询用户信息
	GetByName(name string) (*model.User, error)
	// Create 创建用户
	Create(user *model.User) error
	// Update 更新用户信息
	Update(user *model.User) error
	// List 列出所有用户
	List() []*model.User
}

// MemoryUserStorage 基于内存的用户信息存储实现
type MemoryUserStorage struct {
	mu    sync.RWMutex
	users map[string]*model.User
}

// NewMemoryUserStorage 创建新的内存用户存储实例
func NewMemoryUserStorage() *MemoryUserStorage {
	return &MemoryUserStorage{
		users: make(map[string]*model.User),
	}
}

// GetByName 根据姓名查询用户信息
func (s *MemoryUserStorage) GetByName(name string) (*model.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, exists := s.users[name]
	if !exists {
		return nil, fmt.Errorf("用户 %s 不存在", name)
	}

	// 返回副本，避免外部修改
	userCopy := *user
	return &userCopy, nil
}

// Create 创建用户
func (s *MemoryUserStorage) Create(user *model.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.users[user.Name]; exists {
		return fmt.Errorf("用户 %s 已存在", user.Name)
	}

	now := time.Now()
	user.CreatedAt = now
	user.UpdatedAt = now

	s.users[user.Name] = user
	return nil
}

// Update 更新用户信息
func (s *MemoryUserStorage) Update(user *model.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	existingUser, exists := s.users[user.Name]
	if !exists {
		return fmt.Errorf("用户 %s 不存在", user.Name)
	}

	// 保留创建时间
	user.CreatedAt = existingUser.CreatedAt
	user.UpdatedAt = time.Now()

	s.users[user.Name] = user
	return nil
}

// List 列出所有用户
func (s *MemoryUserStorage) List() []*model.User {
	s.mu.RLock()
	defer s.mu.RUnlock()

	users := make([]*model.User, 0, len(s.users))
	for _, user := range s.users {
		userCopy := *user
		users = append(users, &userCopy)
	}

	return users
}
