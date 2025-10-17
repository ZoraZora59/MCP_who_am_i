package main

import (
	"biz/internal/handler"
	"biz/internal/storage"
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	// 初始化用户存储
	userStorage := storage.NewMemoryUserStorage()

	// 初始化处理器
	userHandler := handler.NewUserHandler(userStorage)

	// 设置路由
	router := gin.Default()
	api := router.Group("/api")
	{
		api.GET("/users", userHandler.ListUsers)
		api.GET("/users/:name", userHandler.GetUser)
		api.POST("/users", userHandler.CreateUser)
		api.PUT("/users/:name", userHandler.UpdateUser)
	}

	server := &http.Server{
		Addr:              ":8080",
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("HTTP server listening on %s", ":8080")

	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("HTTP server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Printf("Shutting down HTTP server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Printf("HTTP server shutdown error: %v", err)
	} else {
		log.Printf("HTTP server exited gracefully")
	}
}
