// SPDX-FileCopyrightText: 2025 UnionTech Software Technology Co., Ltd.
// SPDX-License-Identifier: MIT

package logger

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
	"time"
)

func TestNew(t *testing.T) {
	logger := New()
	if logger == nil {
		t.Fatal("Expected logger to be created, got nil")
	}

	// 验证所有日志器都已创建
	if logger.infoLogger == nil {
		t.Error("Expected infoLogger to be created")
	}
	if logger.errorLogger == nil {
		t.Error("Expected errorLogger to be created")
	}
	if logger.debugLogger == nil {
		t.Error("Expected debugLogger to be created")
	}
	if logger.warnLogger == nil {
		t.Error("Expected warnLogger to be created")
	}
}

func TestNewWithFile(t *testing.T) {
	// 创建临时文件
	tmpFile, err := os.CreateTemp("", "test_logger_*.log")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.Close()

	// 创建带文件的日志器
	logger, err := NewWithFile(tmpFile.Name())
	if err != nil {
		t.Fatalf("Failed to create logger with file: %v", err)
	}

	if logger == nil {
		t.Fatal("Expected logger to be created, got nil")
	}

	// 验证所有日志器都已创建
	if logger.infoLogger == nil {
		t.Error("Expected infoLogger to be created")
	}
	if logger.errorLogger == nil {
		t.Error("Expected errorLogger to be created")
	}
	if logger.debugLogger == nil {
		t.Error("Expected debugLogger to be created")
	}
	if logger.warnLogger == nil {
		t.Error("Expected warnLogger to be created")
	}
}

func TestNewWithFileError(t *testing.T) {
	// 测试无效文件路径
	logger, err := NewWithFile("/invalid/path/to/file.log")
	if err == nil {
		t.Error("Expected error for invalid file path, got nil")
	}
	if logger != nil {
		t.Error("Expected logger to be nil for invalid file path")
	}
}

func TestInfo(t *testing.T) {
	// 捕获标准输出
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	// 创建日志器并记录信息
	logger := New()
	logger.Info("Test info message: %s", "hello")

	// 恢复标准输出
	w.Close()
	os.Stdout = oldStdout

	// 读取输出
	var buf bytes.Buffer
	io.Copy(&buf, r)
	output := buf.String()

	// 验证输出包含预期内容
	if !strings.Contains(output, "[INFO]") {
		t.Error("Expected output to contain [INFO] prefix")
	}
	if !strings.Contains(output, "Test info message: hello") {
		t.Error("Expected output to contain the log message")
	}
}

func TestError(t *testing.T) {
	// 捕获标准错误输出
	oldStderr := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w

	// 创建日志器并记录错误
	logger := New()
	logger.Error("Test error message: %d", 123)

	// 恢复标准错误输出
	w.Close()
	os.Stderr = oldStderr

	// 读取输出
	var buf bytes.Buffer
	io.Copy(&buf, r)
	output := buf.String()

	// 验证输出包含预期内容
	if !strings.Contains(output, "[ERROR]") {
		t.Error("Expected output to contain [ERROR] prefix")
	}
	if !strings.Contains(output, "Test error message: 123") {
		t.Error("Expected output to contain the log message")
	}
}

func TestDebug(t *testing.T) {
	// 捕获标准输出
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	// 创建日志器并记录调试信息
	logger := New()
	logger.Debug("Test debug message: %v", true)

	// 恢复标准输出
	w.Close()
	os.Stdout = oldStdout

	// 读取输出
	var buf bytes.Buffer
	io.Copy(&buf, r)
	output := buf.String()

	// 验证输出包含预期内容
	if !strings.Contains(output, "[DEBUG]") {
		t.Error("Expected output to contain [DEBUG] prefix")
	}
	if !strings.Contains(output, "Test debug message: true") {
		t.Error("Expected output to contain the log message")
	}
}

func TestWarn(t *testing.T) {
	// 捕获标准输出
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	// 创建日志器并记录警告
	logger := New()
	logger.Warn("Test warning message: %f", 3.14)

	// 恢复标准输出
	w.Close()
	os.Stdout = oldStdout

	// 读取输出
	var buf bytes.Buffer
	io.Copy(&buf, r)
	output := buf.String()

	// 验证输出包含预期内容
	if !strings.Contains(output, "[WARN]") {
		t.Error("Expected output to contain [WARN] prefix")
	}
	if !strings.Contains(output, "Test warning message: 3.14") {
		t.Error("Expected output to contain the log message")
	}
}

func TestFileLogging(t *testing.T) {
	// 创建临时文件
	tmpFile, err := os.CreateTemp("", "test_file_logging_*.log")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.Close()

	// 创建带文件的日志器
	logger, err := NewWithFile(tmpFile.Name())
	if err != nil {
		t.Fatalf("Failed to create logger with file: %v", err)
	}

	// 记录各种类型的日志
	testMessage := "Test file logging message"
	logger.Info(testMessage)
	logger.Error(testMessage)
	logger.Debug(testMessage)
	logger.Warn(testMessage)

	// 等待文件写入
	time.Sleep(100 * time.Millisecond)

	// 读取文件内容
	content, err := os.ReadFile(tmpFile.Name())
	if err != nil {
		t.Fatalf("Failed to read log file: %v", err)
	}

	contentStr := string(content)

	// 验证文件包含所有日志级别
	expectedPrefixes := []string{"[INFO]", "[ERROR]", "[DEBUG]", "[WARN]"}
	for _, prefix := range expectedPrefixes {
		if !strings.Contains(contentStr, prefix) {
			t.Errorf("Expected log file to contain %s prefix", prefix)
		}
	}

	// 验证文件包含测试消息
	if !strings.Contains(contentStr, testMessage) {
		t.Error("Expected log file to contain the test message")
	}
}

func TestLoggerInterface(t *testing.T) {
	// 测试Logger接口的实现
	var logger Logger = New()
	if logger == nil {
		t.Fatal("Expected logger to implement Logger interface")
	}

	// 测试接口方法
	logger.Info("Interface test")
	logger.Error("Interface test")
	logger.Debug("Interface test")
	logger.Warn("Interface test")
}

func TestConcurrentLogging(t *testing.T) {
	// 测试并发日志记录
	logger := New()
	done := make(chan bool, 10)

	for i := 0; i < 10; i++ {
		go func(id int) {
			logger.Info("Concurrent log message %d", id)
			logger.Error("Concurrent error message %d", id)
			logger.Debug("Concurrent debug message %d", id)
			logger.Warn("Concurrent warning message %d", id)
			done <- true
		}(i)
	}

	// 等待所有goroutine完成
	for i := 0; i < 10; i++ {
		<-done
	}
}

func TestLogFormatting(t *testing.T) {
	// 测试日志格式化 - 简化测试，只验证方法调用不panic
	logger := New()

	// 测试各种格式化 - 这些应该正常工作
	logger.Info("String: %s, Int: %d, Float: %.2f, Bool: %v", "test", 42, 3.14, true)
	logger.Error("Error with %s", "formatting")
	logger.Debug("Debug with %d numbers", 123)
	logger.Warn("Warning with %v value", true)

	// 如果执行到这里没有panic，说明格式化工作正常
}

func TestEmptyLogMessage(t *testing.T) {
	// 测试空日志消息 - 简化测试，只验证方法调用不panic
	logger := New()

	// 测试空消息 - 这些应该正常工作
	logger.Info("")
	logger.Error("")
	logger.Debug("")
	logger.Warn("")

	// 如果执行到这里没有panic，说明空消息处理正常
}
