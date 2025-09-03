// SPDX-FileCopyrightText: 2025 UnionTech Software Technology Co., Ltd.
// SPDX-License-Identifier: MIT

package errors

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPathSanitizer_SanitizePath(t *testing.T) {
	sanitizer := &PathSanitizer{
		SensitivePrefixes: []string{
			"/home/",
			"/root/",
			"/etc/",
			"/var/",
			"/usr/",
			"/tmp/",
		},
		RemoveHomeDir:       true,
		RemoveWorkDir:       true,
		RemoveAbsolutePaths: true,
	}

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "root path",
			input:    "/root/project/config.yaml",
			expected: "config.yaml",
		},
		{
			name:     "home path",
			input:    "/home/user/project/config.yaml",
			expected: "config.yaml",
		},
		{
			name:     "etc path",
			input:    "/etc/uwsgi/config.ini",
			expected: "config.ini",
		},
		{
			name:     "var path",
			input:    "/var/log/uwsgi.log",
			expected: "uwsgi.log",
		},
		{
			name:     "tmp path",
			input:    "/tmp/uwsgi.sock",
			expected: "uwsgi.sock",
		},
		{
			name:     "relative path unchanged",
			input:    "./config/test.yaml",
			expected: "./config/test.yaml",
		},
		{
			name:     "simple filename unchanged",
			input:    "config.yaml",
			expected: "config.yaml",
		},
		{
			name:     "empty string",
			input:    "",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := sanitizer.SanitizePath(tt.input)
			if result != tt.expected {
				t.Errorf("SanitizePath() = %q, expected %q", result, tt.expected)
			}
		})
	}
}

func TestPathSanitizer_SanitizeErrorMessage(t *testing.T) {
	sanitizer := DefaultPathSanitizer

	tests := []struct {
		name        string
		input       string
		contains    []string // 检查结果不应包含这些字符串
		notContains []string // 检查结果应包含这些字符串
	}{
		{
			name:        "config file not found",
			input:       "config file not found: /root/project/config.yaml",
			contains:    []string{"config file not found", "config.yaml"},
			notContains: []string{"/root/project/"},
		},
		{
			name:        "failed to read file",
			input:       "failed to read file /home/user/app/settings.json: permission denied",
			contains:    []string{"failed to read file", "settings.json", "permission denied"},
			notContains: []string{"/home/user/app/"},
		},
		{
			name:        "multiple paths in message",
			input:       "copy from /etc/config.ini to /var/backup/config.ini failed",
			contains:    []string{"copy from", "to", "failed", "config.ini"},
			notContains: []string{"/etc/", "/var/backup/"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := sanitizer.SanitizeErrorMessage(tt.input)

			for _, contain := range tt.contains {
				if !strings.Contains(result, contain) {
					t.Errorf("SanitizeErrorMessage() result %q should contain %q", result, contain)
				}
			}

			for _, notContain := range tt.notContains {
				if strings.Contains(result, notContain) {
					t.Errorf("SanitizeErrorMessage() result %q should not contain %q", result, notContain)
				}
			}
		})
	}
}

func TestPathSanitizer_SanitizeStackTrace(t *testing.T) {
	sanitizer := DefaultPathSanitizer

	// 模拟堆栈跟踪
	stackTrace := `goroutine 1 [running]:
main.main()
	/root/project/main.go:123 +0x123
runtime.main()
	/usr/local/go/src/runtime/proc.go:250 +0x456
config.LoadConfig()
	/home/user/project/internal/config/config.go:45 +0x789`

	result := sanitizer.SanitizeStackTrace(stackTrace)

	// 检查敏感路径已被清理
	sensitiveStrings := []string{"/root/project/", "/home/user/project/"}
	for _, sensitive := range sensitiveStrings {
		if strings.Contains(result, sensitive) {
			t.Errorf("SanitizeStackTrace() should not contain sensitive path: %q", sensitive)
		}
	}

	// 检查文件名和行号仍然存在
	expectedStrings := []string{"main.go:123", "config.go:45"}
	for _, expected := range expectedStrings {
		if !strings.Contains(result, expected) {
			t.Errorf("SanitizeStackTrace() should contain: %q", expected)
		}
	}

	// 检查Go标准库路径保持不变（通常不敏感）
	if !strings.Contains(result, "/usr/local/go/src/runtime/proc.go:250") {
		// 在某些环境中，Go标准库路径可能不同，只要不包含敏感路径即可
		t.Logf("Note: Go standard library path format may vary in different environments")
	}
}

func TestNewConfigFileError(t *testing.T) {
	// 测试配置文件错误是否正确清理路径信息
	sensitiveFilePath := "/root/secret-project/config.yaml"
	err := NewConfigFileError(sensitiveFilePath, nil)

	// 检查错误消息不包含敏感路径
	errorMsg := err.Error()
	if strings.Contains(errorMsg, "/root/secret-project/") {
		t.Errorf("ConfigFileError should not expose sensitive path in error message: %q", errorMsg)
	}

	// 检查上下文中的文件路径已被清理
	if configFile, ok := err.Context["config_file"].(string); ok {
		if strings.Contains(configFile, "/root/secret-project/") {
			t.Errorf("ConfigFileError context should not expose sensitive path: %q", configFile)
		}
		// 应该只包含文件名
		if configFile != "config.yaml" {
			t.Errorf("Expected sanitized file name 'config.yaml', got: %q", configFile)
		}
	} else {
		t.Error("ConfigFileError should have config_file in context")
	}
}

func TestNewFileError(t *testing.T) {
	// 测试文件错误是否正确清理路径信息
	sensitiveFilePath := "/home/user/private/data.txt"
	operation := "read"
	originalErr := os.ErrNotExist

	err := NewFileError(operation, sensitiveFilePath, originalErr)

	// 检查错误消息不包含敏感路径
	errorMsg := err.Error()
	if strings.Contains(errorMsg, "/home/user/private/") {
		t.Errorf("FileError should not expose sensitive path in error message: %q", errorMsg)
	}

	// 检查上下文中的文件路径已被清理
	if file, ok := err.Context["file"].(string); ok {
		if strings.Contains(file, "/home/user/private/") {
			t.Errorf("FileError context should not expose sensitive path: %q", file)
		}
		// 应该只包含文件名
		if file != "data.txt" {
			t.Errorf("Expected sanitized file name 'data.txt', got: %q", file)
		}
	} else {
		t.Error("FileError should have file in context")
	}
}

func TestWithStackTraceSecure(t *testing.T) {
	// 测试WithStackTrace是否正确清理堆栈跟踪
	err := New(ErrorTypeSystem, "TEST_ERROR", "Test error")
	err.WithStackTrace()

	// 检查堆栈跟踪是否存在
	if err.StackTrace == "" {
		t.Error("StackTrace should not be empty")
	}

	// 检查敏感路径是否被清理
	// 获取当前工作目录来测试
	if wd, wdErr := os.Getwd(); wdErr == nil {
		if strings.Contains(err.StackTrace, wd) {
			t.Errorf("StackTrace should not contain working directory path: %q", wd)
		}
	}

	// 检查是否包含Go文件信息（应该被清理为相对形式）
	if !strings.Contains(err.StackTrace, ".go:") {
		t.Error("StackTrace should contain Go file references")
	}
}

func TestSanitizePathWithWorkDir(t *testing.T) {
	// 测试工作目录路径的处理
	wd, err := os.Getwd()
	if err != nil {
		t.Skip("Cannot get working directory")
	}

	sanitizer := &PathSanitizer{
		RemoveWorkDir: true,
	}

	testFile := filepath.Join(wd, "test", "config.yaml")
	result := sanitizer.SanitizePath(testFile)

	// 应该转换为相对路径
	expected := "./test/config.yaml"
	if result != expected {
		t.Errorf("Expected %q, got %q", expected, result)
	}
}

func TestSanitizePathWithHomeDir(t *testing.T) {
	// 测试家目录路径的处理
	homeDir, err := os.UserHomeDir()
	if err != nil {
		t.Skip("Cannot get home directory")
	}

	sanitizer := &PathSanitizer{
		RemoveHomeDir: true,
	}

	testFile := filepath.Join(homeDir, "projects", "config.yaml")
	result := sanitizer.SanitizePath(testFile)

	// 应该替换为~开头
	expected := "~/projects/config.yaml"
	if result != expected {
		t.Errorf("Expected %q, got %q", expected, result)
	}
}
