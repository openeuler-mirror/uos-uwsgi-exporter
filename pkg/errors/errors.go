// SPDX-FileCopyrightText: 2025 UnionTech Software Technology Co., Ltd.
// SPDX-License-Identifier: MIT

// Package errors 提供结构化的错误处理功能
package errors

import (
	"context"
	"fmt"
	"net"
	"runtime"
	"strings"
	"time"
)

// ErrorType 错误类型枚举
type ErrorType string

const (
	// 连接相关错误
	ErrorTypeConnection ErrorType = "connection"
	ErrorTypeTimeout    ErrorType = "timeout"
	ErrorTypeNetwork    ErrorType = "network"

	// 配置相关错误
	ErrorTypeConfig     ErrorType = "config"
	ErrorTypeValidation ErrorType = "validation"

	// 数据处理错误
	ErrorTypeParser ErrorType = "parser"
	ErrorTypeFormat ErrorType = "format"

	// 系统错误
	ErrorTypeSystem   ErrorType = "system"
	ErrorTypeResource ErrorType = "resource"

	// 业务逻辑错误
	ErrorTypeBusiness ErrorType = "business"
	ErrorTypeAuth     ErrorType = "auth"
)

// Severity 错误严重程度
type Severity string

const (
	SeverityLow      Severity = "low"      // 轻微错误，不影响主要功能
	SeverityMedium   Severity = "medium"   // 中等错误，影响部分功能
	SeverityHigh     Severity = "high"     // 严重错误，影响主要功能
	SeverityCritical Severity = "critical" // 致命错误，服务不可用
)

// StructuredError 结构化错误类型
type StructuredError struct {
	Type       ErrorType              `json:"type"`
	Code       string                 `json:"code"`
	Message    string                 `json:"message"`
	Details    string                 `json:"details,omitempty"`
	Context    map[string]interface{} `json:"context,omitempty"`
	Cause      error                  `json:"-"`
	Timestamp  time.Time              `json:"timestamp"`
	Severity   Severity               `json:"severity"`
	Retryable  bool                   `json:"retryable"`
	Component  string                 `json:"component"`
	Operation  string                 `json:"operation,omitempty"`
	StackTrace string                 `json:"stack_trace,omitempty"`
}

// Error 实现error接口
func (e *StructuredError) Error() string {
	if e.Details != "" {
		return fmt.Sprintf("[%s:%s] %s: %s", e.Type, e.Code, e.Message, e.Details)
	}
	return fmt.Sprintf("[%s:%s] %s", e.Type, e.Code, e.Message)
}

// Unwrap 实现errors.Unwrap接口
func (e *StructuredError) Unwrap() error {
	return e.Cause
}

// WithContext 添加上下文信息
func (e *StructuredError) WithContext(key string, value interface{}) *StructuredError {
	if e.Context == nil {
		e.Context = make(map[string]interface{})
	}
	e.Context[key] = value
	return e
}

// WithOperation 设置操作信息
func (e *StructuredError) WithOperation(operation string) *StructuredError {
	e.Operation = operation
	return e
}

// WithStackTrace 添加堆栈跟踪
func (e *StructuredError) WithStackTrace() *StructuredError {
	buf := make([]byte, 4096)
	n := runtime.Stack(buf, false)
	e.StackTrace = string(buf[:n])
	return e
}

// IsRetryable 判断错误是否可重试
func (e *StructuredError) IsRetryable() bool {
	return e.Retryable
}

// GetSeverity 获取错误严重程度
func (e *StructuredError) GetSeverity() Severity {
	return e.Severity
}

// New 创建新的结构化错误
func New(errorType ErrorType, code, message string) *StructuredError {
	return &StructuredError{
		Type:      errorType,
		Code:      code,
		Message:   message,
		Timestamp: time.Now(),
		Severity:  SeverityMedium,
		Retryable: false,
	}
}

// Wrap 包装现有错误为结构化错误
func Wrap(err error, errorType ErrorType, code, message string) *StructuredError {
	return &StructuredError{
		Type:      errorType,
		Code:      code,
		Message:   message,
		Cause:     err,
		Timestamp: time.Now(),
		Severity:  SeverityMedium,
		Retryable: false,
	}
}

// 预定义的错误构造函数

// NewConnectionError 创建连接错误
func NewConnectionError(socket, operation string, cause error) *StructuredError {
	err := Wrap(cause, ErrorTypeConnection, "CONN_FAILED", "Connection failed")
	err.WithContext("socket", socket)
	err.WithOperation(operation)
	err.Severity = SeverityHigh
	err.Retryable = isRetryableConnectionError(cause)
	return err
}

// NewTimeoutError 创建超时错误
func NewTimeoutError(operation string, timeout time.Duration, cause error) *StructuredError {
	err := Wrap(cause, ErrorTypeTimeout, "TIMEOUT", "Operation timeout")
	err.WithOperation(operation)
	err.WithContext("timeout", timeout.String())
	err.Severity = SeverityMedium
	err.Retryable = true
	return err
}

// NewConfigError 创建配置错误
func NewConfigError(field, value, reason string) *StructuredError {
	err := New(ErrorTypeConfig, "CONFIG_INVALID", "Invalid configuration")
	err.WithContext("field", field)
	err.WithContext("value", value)
	err.Details = reason
	err.Severity = SeverityCritical
	err.Retryable = false
	return err
}

// NewParserError 创建解析错误
func NewParserError(format, data string, cause error) *StructuredError {
	err := Wrap(cause, ErrorTypeParser, "PARSE_FAILED", "Failed to parse data")
	err.WithContext("format", format)
	err.WithContext("data_preview", truncateString(data, 100))
	err.Severity = SeverityMedium
	err.Retryable = false
	return err
}

// NewValidationError 创建验证错误
func NewValidationError(field, value, constraint string) *StructuredError {
	err := New(ErrorTypeValidation, "VALIDATION_FAILED", "Validation failed")
	err.WithContext("field", field)
	err.WithContext("value", value)
	err.WithContext("constraint", constraint)
	err.Severity = SeverityMedium
	err.Retryable = false
	return err
}

// NewSystemError 创建系统错误
func NewSystemError(operation string, cause error) *StructuredError {
	err := Wrap(cause, ErrorTypeSystem, "SYSTEM_ERROR", "System operation failed")
	err.WithOperation(operation)
	err.Severity = SeverityHigh
	err.Retryable = isRetryableSystemError(cause)
	return err
}

// 错误检查辅助函数

// IsConnectionError 检查是否为连接错误
func IsConnectionError(err error) bool {
	var structErr *StructuredError
	if As(err, &structErr) {
		return structErr.Type == ErrorTypeConnection
	}
	return false
}

// IsTimeoutError 检查是否为超时错误
func IsTimeoutError(err error) bool {
	// 检查结构化错误
	var structErr *StructuredError
	if As(err, &structErr) {
		return structErr.Type == ErrorTypeTimeout
	}

	// 检查网络超时错误
	var netErr net.Error
	if As(err, &netErr) {
		return netErr.Timeout()
	}

	// 检查上下文超时
	if err == context.DeadlineExceeded {
		return true
	}

	return false
}

// IsRetryable 检查错误是否可重试
func IsRetryable(err error) bool {
	var structErr *StructuredError
	if As(err, &structErr) {
		return structErr.Retryable
	}

	// 对于非结构化错误，使用启发式判断
	return isRetryableConnectionError(err) || isRetryableSystemError(err)
}

// GetSeverity 获取错误严重程度
func GetSeverity(err error) Severity {
	var structErr *StructuredError
	if As(err, &structErr) {
		return structErr.Severity
	}
	return SeverityMedium
}

// 内部辅助函数

// isRetryableConnectionError 判断连接错误是否可重试
func isRetryableConnectionError(err error) bool {
	if err == nil {
		return false
	}

	errStr := strings.ToLower(err.Error())

	// 网络相关的临时错误
	retryablePatterns := []string{
		"connection refused",
		"network is unreachable",
		"no route to host",
		"timeout",
		"temporary failure",
		"try again",
		"resource temporarily unavailable",
	}

	for _, pattern := range retryablePatterns {
		if strings.Contains(errStr, pattern) {
			return true
		}
	}

	return false
}

// isRetryableSystemError 判断系统错误是否可重试
func isRetryableSystemError(err error) bool {
	if err == nil {
		return false
	}

	errStr := strings.ToLower(err.Error())

	// 系统资源相关的临时错误
	retryablePatterns := []string{
		"too many open files",
		"resource temporarily unavailable",
		"no space left on device",
		"disk full",
	}

	for _, pattern := range retryablePatterns {
		if strings.Contains(errStr, pattern) {
			return true
		}
	}

	return false
}

// truncateString 截断字符串
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

// As 是 errors.As 的别名，用于类型断言
func As(err error, target interface{}) bool {
	// 简单实现，实际项目中应该使用 errors.As
	if err == nil {
		return false
	}

	switch t := target.(type) {
	case **StructuredError:
		if structErr, ok := err.(*StructuredError); ok {
			*t = structErr
			return true
		}
	case *net.Error:
		if netErr, ok := err.(net.Error); ok {
			*t = netErr
			return true
		}
	}

	return false
}

// ErrorHandler 错误处理器接口
type ErrorHandler interface {
	HandleError(err error, component string) error
}

// DefaultErrorHandler 默认错误处理器
type DefaultErrorHandler struct {
	Logger interface {
		WithError(error) interface {
			Error(string)
			Warn(string)
			Info(string)
		}
		WithField(string, interface{}) interface {
			Error(string)
			Warn(string)
			Info(string)
		}
	}
}

// HandleError 处理错误
func (h *DefaultErrorHandler) HandleError(err error, component string) error {
	if err == nil {
		return nil
	}

	var structErr *StructuredError
	if As(err, &structErr) {
		// 结构化错误的处理
		logger := h.Logger.WithField("component", component)

		// 根据严重程度选择日志级别
		switch structErr.Severity {
		case SeverityCritical, SeverityHigh:
			logger.Error(structErr.Message)
		case SeverityMedium:
			logger.Warn(structErr.Message)
		case SeverityLow:
			logger.Info(structErr.Message)
		}

		return structErr
	}

	// 非结构化错误的处理
	h.Logger.WithField("component", component).Error("Unhandled error")
	return err
}
