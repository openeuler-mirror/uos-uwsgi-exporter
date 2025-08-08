// SPDX-FileCopyrightText: 2025 UnionTech Software Technology Co., Ltd.
// SPDX-License-Identifier: MIT

package server

import (
	"fmt"
	"net/http"
	"time"

	"uos_uwsgi_exporter/internal/config"
	"uos_uwsgi_exporter/internal/exporter"
	"uos_uwsgi_exporter/pkg/ratelimit"
)

// Server HTTP服务器
type Server struct {
	*http.Server
	exporter *exporter.Exporter
}

// New 创建新的HTTP服务器
func New(cfg *config.Config) *Server {
	// 创建导出器
	exp := exporter.New(cfg)

	// 创建路由器
	mux := http.NewServeMux()

	// 设置路由
	mux.HandleFunc("/", handleLandingPage)
	mux.HandleFunc("/healthz", handleHealthCheck)
	mux.HandleFunc(cfg.MetricsPath, exp.HandleMetrics)

	// 创建服务器
	srv := &http.Server{
		Addr:         fmt.Sprintf("%s:%d", cfg.Address, cfg.Port),
		Handler:      mux,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// 添加限流中间件
	if cfg.RateLimit > 0 {
		limiter := ratelimit.New(cfg.RateLimit)
		srv.Handler = limiter.Middleware(srv.Handler)
	}

	return &Server{
		Server:   srv,
		exporter: exp,
	}
}

// handleLandingPage 处理着陆页
func handleLandingPage(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	html := `<!DOCTYPE html>
<html>
<head>
    <title>uWSGI Exporter</title>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <style>
        body { font-family: Arial, sans-serif; margin: 40px; }
        .container { max-width: 800px; margin: 0 auto; }
        h1 { color: #333; }
        .endpoint { background: #f5f5f5; padding: 10px; margin: 10px 0; border-radius: 5px; }
        .endpoint a { color: #0066cc; text-decoration: none; }
        .endpoint a:hover { text-decoration: underline; }
    </style>
</head>
<body>
    <div class="container">
        <h1>uWSGI Exporter</h1>
        <p>这是一个用于监控uWSGI应用服务器的Prometheus导出器。</p>
        
        <div class="endpoint">
            <strong>指标端点:</strong> <a href="/metrics">/metrics</a>
        </div>
        
        <div class="endpoint">
            <strong>健康检查:</strong> <a href="/healthz">/healthz</a>
        </div>
        
        <h2>收集的指标</h2>
        <ul>
            <li>uwsgi_listen_queue: 监听队列长度</li>
            <li>uwsgi_listen_queue_errors: 监听队列错误数</li>
            <li>uwsgi_worker_requests: Worker处理的请求数</li>
            <li>uwsgi_worker_exceptions: Worker异常数</li>
            <li>uwsgi_app_requests: 应用处理的请求数</li>
        </ul>
    </div>
</body>
</html>`

	w.Write([]byte(html))
}

// handleHealthCheck 处理健康检查
func handleHealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	response := `{"status":"ok","timestamp":"` + time.Now().Format(time.RFC3339) + `"}`
	w.Write([]byte(response))
}
