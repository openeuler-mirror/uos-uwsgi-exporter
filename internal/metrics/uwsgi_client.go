// SPDX-FileCopyrightText: 2025 UnionTech Software Technology Co., Ltd.
// SPDX-License-Identifier: MIT

package metrics

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"strings"
	"time"
)

// uWSGIStats uWSGI统计信息结构
type uWSGIStats struct {
	Version           string                 `json:"version"`
	ListenQueue       int                    `json:"listen_queue"`
	ListenQueueErrors int                    `json:"listen_queue_errors"`
	SignalQueue       int                    `json:"signal_queue"`
	Load              int                    `json:"load"`
	PID               int                    `json:"pid"`
	UID               int                    `json:"uid"`
	GID               int                    `json:"gid"`
	Cores             int                    `json:"cores"`
	Workers           []WorkerStats          `json:"workers"`
	Apps              []AppStats             `json:"apps"`
	Sockets           []interface{}          `json:"sockets"`
	Cache             map[string]interface{} `json:"cache"`
	Locks             []interface{}          `json:"locks"`
	Shared            map[string]interface{} `json:"shared"`
	Mule              []interface{}          `json:"mule"`
	Spooler           []interface{}          `json:"spooler"`
	SNMP              map[string]interface{} `json:"snmp"`
	Stats             map[string]interface{} `json:"stats"`
}

// WorkerStats Worker统计信息
type WorkerStats struct {
	ID            int    `json:"id"`
	PID           int    `json:"pid"`
	Requests      int    `json:"requests"`
	Exceptions    int    `json:"exceptions"`
	Status        string `json:"status"`
	RSS           int    `json:"rss"`
	VSZ           int    `json:"vsz"`
	RunningTime   int    `json:"running_time"`
	LastSpawn     int    `json:"last_spawn"`
	RespawnCount  int    `json:"respawn_count"`
	HarakiriCount int    `json:"harakiri_count"`
	Signals       int    `json:"signals"`
	SignalQueue   int    `json:"signal_queue"`
	Cheap         int    `json:"cheap"`
	Busy          int    `json:"busy"`
	Accepting     int    `json:"accepting"`
	DeltaRequests int    `json:"delta_requests"`
	Weight        int    `json:"weight"`
	AvgRt         int    `json:"avg_rt"`
	Tx            int    `json:"tx"`
	Rx            int    `json:"rx"`
	Qlen          int    `json:"qlen"`
	QlenErrors    int    `json:"qlen_errors"`
	QlenMax       int    `json:"qlen_max"`
	QlenMaxErrors int    `json:"qlen_max_errors"`
}

// AppStats 应用统计信息
type AppStats struct {
	ID                int    `json:"id"`
	Modifier1         int    `json:"modifier1"`
	MountPoint        string `json:"mount_point"`
	StartupTime       int    `json:"startup_time"`
	Requests          int    `json:"requests"`
	Exceptions        int    `json:"exceptions"`
	Chdir             string `json:"chdir"`
	Script            string `json:"script"`
	Callable          string `json:"callable"`
	MasterPID         int    `json:"master_pid"`
	WorkerPID         int    `json:"worker_pid"`
	Chroot            string `json:"chroot"`
	Virtualenv        string `json:"virtualenv"`
	PythonPath        string `json:"python_path"`
	PythonVersion     string `json:"python_version"`
	PythonHome        string `json:"python_home"`
	PythonExecutable  string `json:"python_executable"`
	PythonPrefix      string `json:"python_prefix"`
	PythonLib         string `json:"python_lib"`
	PythonSite        string `json:"python_site"`
	PythonVersionInfo []int  `json:"python_version_info"`
}

// uWSGIClient uWSGI客户端
type uWSGIClient struct {
	socket     string
	socketType string
	timeout    time.Duration
}

// NewuWSGIClient 创建新的uWSGI客户端
func NewuWSGIClient(socket, socketType string, timeout time.Duration) *uWSGIClient {
	return &uWSGIClient{
		socket:     socket,
		socketType: socketType,
		timeout:    timeout,
	}
}

// GetStats 获取uWSGI统计信息
func (c *uWSGIClient) GetStats() (*uWSGIStats, error) {
	var conn net.Conn
	var err error

	switch c.socketType {
	case "unix":
		conn, err = net.DialTimeout("unix", c.socket, c.timeout)
	case "tcp":
		conn, err = net.DialTimeout("tcp", c.socket, c.timeout)
	default:
		// 自动检测socket类型
		if strings.HasPrefix(c.socket, "/") || strings.HasPrefix(c.socket, "./") {
			conn, err = net.DialTimeout("unix", c.socket, c.timeout)
		} else {
			conn, err = net.DialTimeout("tcp", c.socket, c.timeout)
		}
	}

	if err != nil {
		return nil, fmt.Errorf("failed to connect to uWSGI socket %s: %w", c.socket, err)
	}
	defer conn.Close()

	// 设置超时
	if err := conn.SetDeadline(time.Now().Add(c.timeout)); err != nil {
		return nil, fmt.Errorf("failed to set deadline: %w", err)
	}

	// 发送统计请求
	if _, err := conn.Write([]byte("")); err != nil {
		return nil, fmt.Errorf("failed to write stats request: %w", err)
	}

	// 读取响应
	var response strings.Builder
	var jsonStarted bool
	var braceCount int
	scanner := bufio.NewScanner(conn)

	for scanner.Scan() {
		line := scanner.Text()

		// 跳过空行
		if line == "" {
			continue
		}

		// 跳过错误信息行（通常以特定前缀开始）
		if strings.HasPrefix(line, "Ncat:") ||
			strings.Contains(line, "Connection reset by peer") ||
			strings.Contains(line, "Connection refused") {
			continue
		}

		// 检测JSON开始
		if !jsonStarted && strings.Contains(line, "{") {
			jsonStarted = true
		}

		// 只保留JSON数据
		if jsonStarted {
			response.WriteString(line)

			// 计算大括号数量来判断JSON是否完整
			for _, char := range line {
				if char == '{' {
					braceCount++
				} else if char == '}' {
					braceCount--
				}
			}

			// 如果大括号匹配，说明JSON完整
			if braceCount == 0 {
				break
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// 检查是否获取到有效的JSON数据
	jsonData := response.String()
	if jsonData == "" {
		return nil, fmt.Errorf("no valid JSON data received from uWSGI stats socket")
	}

	// 解析JSON响应
	var stats uWSGIStats
	if err := json.Unmarshal([]byte(jsonData), &stats); err != nil {
		return nil, fmt.Errorf("failed to parse uWSGI stats JSON: %w (data: %s)", err, jsonData)
	}

	return &stats, nil
}

// IsUnixSocket 检查是否为Unix socket
func (c *uWSGIClient) IsUnixSocket() bool {
	return c.socketType == "unix" ||
		strings.HasPrefix(c.socket, "/") ||
		strings.HasPrefix(c.socket, "./")
}

// IsTCPSocket 检查是否为TCP socket
func (c *uWSGIClient) IsTCPSocket() bool {
	return c.socketType == "tcp" ||
		(!strings.HasPrefix(c.socket, "/") && !strings.HasPrefix(c.socket, "./"))
}

// ValidateSocket 验证socket是否可访问
func (c *uWSGIClient) ValidateSocket() error {
	if c.IsUnixSocket() {
		// 检查Unix socket文件是否存在
		if _, err := os.Stat(c.socket); os.IsNotExist(err) {
			return fmt.Errorf("Unix socket file does not exist: %s", c.socket)
		}
	} else {
		// 检查TCP地址格式
		host, port, err := net.SplitHostPort(c.socket)
		if err != nil {
			return fmt.Errorf("invalid TCP socket format: %s", c.socket)
		}
		if host == "" || port == "" {
			return fmt.Errorf("invalid TCP socket format: %s", c.socket)
		}
	}
	return nil
}
