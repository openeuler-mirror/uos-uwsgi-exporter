// SPDX-FileCopyrightText: 2025 UnionTech Software Technology Co., Ltd.
// SPDX-License-Identifier: MIT

package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"uos_uwsgi_exporter/internal/config"
	"uos_uwsgi_exporter/internal/server"
)

var (
	version = "dev"
	commit  = "unknown"
	date    = "unknown"
)

func main() {
	// 解析命令行参数
	cfg := config.ParseFlags()

	// 显示版本信息
	if cfg.ShowVersion {
		fmt.Printf("uos_uwsgi_exporter version %s (commit: %s, date: %s)\n", version, commit, date)
		os.Exit(0)
	}

	// 创建HTTP服务器
	srv := server.New(cfg)

	// 启动服务器
	go func() {
		log.Printf("Starting server on %s:%d", cfg.Address, cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// 优雅关闭
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
