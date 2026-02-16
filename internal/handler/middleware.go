package handler

import (
	"log"
	"net/http"
	"time"
)

// LoggingMiddleware 记录请求日志
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		// 格式：时间 HTTP方法 路径 耗时
		log.Printf("[%s] %s %s %v", start.Format(time.RFC3339), r.Method, r.URL.Path, time.Since(start))
	})
}

// AuthMiddleware 检查 X-API-KEY
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiKey := r.Header.Get("X-API-KEY")
		if apiKey != "your-secret-key" { // 这里可以自定义你的 key
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"error": "Unauthorized: Invalid API Key"}`))
			return
		}
		next.ServeHTTP(w, r)
	})
}
