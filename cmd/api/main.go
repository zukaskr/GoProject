package main

import (
	"context"
	"fmt"
	"go-assignment/internal/handler"
	"go-assignment/internal/repository"
	"go-assignment/internal/repository/_postgres"
	"go-assignment/pkg/modules"
	"net/http"
	"time"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	dbConfig := &modules.PostgreConfig{
		Host: "localhost", Port: "5432", Username: "sunkarberik",
		Password: "", DBName: "practice3_db", SSLMode: "disable",
	}

	dialect := _postgres.NewPGXDialect(ctx, dbConfig)
	repos := repository.NewRepositories(dialect)

	// 这里你可以选择直接用 repo，或者再包一层 usecase (作业 2 要求)
	userHandler := handler.NewHandler(repos.UserRepository)

	// 设置路由并包装中间件
	mux := http.NewServeMux()

	// 注册用户接口，并应用中间件
	usersHandler := http.HandlerFunc(userHandler.GetUsersHandler)
	mux.Handle("/users", handler.LoggingMiddleware(handler.AuthMiddleware(usersHandler)))

	// 健康检查 (无需认证)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	fmt.Println("--------------------------------")
	fmt.Println("🚀 安全服务器已启动: http://localhost:8080")
	fmt.Println("注意：访问 /users 现在需要 Header: X-API-KEY = your-secret-key")
	fmt.Println("--------------------------------")

	if err := server.ListenAndServe(); err != nil {
		fmt.Printf("Server failed: %v\n", err)
	}
	// 在 main 函数的路由部分添加
	mux.Handle("/user", handler.LoggingMiddleware(handler.AuthMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			userHandler.GetUserByIDHandler(w, r)
		case http.MethodDelete:
			userHandler.DeleteUserHandler(w, r)
		}
	}))))
}
