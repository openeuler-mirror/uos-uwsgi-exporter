// SPDX-FileCopyrightText: 2025 UnionTech Software Technology Co., Ltd.
// SPDX-License-Identifier: MIT

package logger

import (
	"log"
	"os"
)

// Logger 日志接口
type Logger interface {
	Info(format string, args ...interface{})
	Error(format string, args ...interface{})
	Debug(format string, args ...interface{})
	Warn(format string, args ...interface{})
}

// DefaultLogger 默认日志实现
type DefaultLogger struct {
	infoLogger  *log.Logger
	errorLogger *log.Logger
	debugLogger *log.Logger
	warnLogger  *log.Logger
}

// New 创建新的日志器
func New() *DefaultLogger {
	return &DefaultLogger{
		infoLogger:  log.New(os.Stdout, "[INFO] ", log.LstdFlags),
		errorLogger: log.New(os.Stderr, "[ERROR] ", log.LstdFlags),
		debugLogger: log.New(os.Stdout, "[DEBUG] ", log.LstdFlags),
		warnLogger:  log.New(os.Stdout, "[WARN] ", log.LstdFlags),
	}
}

// NewWithFile 创建带文件输出的日志器
func NewWithFile(filename string) (*DefaultLogger, error) {
	file, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		return nil, err
	}

	return &DefaultLogger{
		infoLogger:  log.New(file, "[INFO] ", log.LstdFlags),
		errorLogger: log.New(file, "[ERROR] ", log.LstdFlags),
		debugLogger: log.New(file, "[DEBUG] ", log.LstdFlags),
		warnLogger:  log.New(file, "[WARN] ", log.LstdFlags),
	}, nil
}

// Info 记录信息日志
func (l *DefaultLogger) Info(format string, args ...interface{}) {
	l.infoLogger.Printf(format, args...)
}

// Error 记录错误日志
func (l *DefaultLogger) Error(format string, args ...interface{}) {
	l.errorLogger.Printf(format, args...)
}

// Debug 记录调试日志
func (l *DefaultLogger) Debug(format string, args ...interface{}) {
	l.debugLogger.Printf(format, args...)
}

// Warn 记录警告日志
func (l *DefaultLogger) Warn(format string, args ...interface{}) {
	l.warnLogger.Printf(format, args...)
}
