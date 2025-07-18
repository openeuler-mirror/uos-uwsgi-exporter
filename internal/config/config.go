package config

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

// Config 配置结构体
type Config struct {
	Address     string
	Port        int
	MetricsPath string
	ConfigFile  string
	ShowVersion bool

	// uWSGI 配置
	Sockets     []string
	SocketTypes map[string]string

	// 日志配置
	LogLevel string
	LogFile  string

	// 限流配置
	RateLimit int
}

// ParseFlags 解析命令行参数
func ParseFlags() *Config {
	cfg := &Config{}

	// 基础配置
	flag.StringVar(&cfg.Address, "address", "0.0.0.0", "监听地址")
	flag.IntVar(&cfg.Port, "port", 9070, "监听端口")
	flag.StringVar(&cfg.MetricsPath, "metrics-path", "/metrics", "指标路径")
	flag.StringVar(&cfg.ConfigFile, "config", "", "配置文件路径")
	flag.BoolVar(&cfg.ShowVersion, "version", false, "显示版本信息")

	// 日志配置
	flag.StringVar(&cfg.LogLevel, "log-level", "info", "日志级别")
	flag.StringVar(&cfg.LogFile, "log-file", "", "日志文件路径")

	// 限流配置
	flag.IntVar(&cfg.RateLimit, "rate-limit", 100, "每秒请求限制")

	// uWSGI socket 配置
	var sockets string
	flag.StringVar(&sockets, "sockets", "", "uWSGI socket列表，逗号分隔")

	flag.Parse()

	// 处理 socket 配置
	if sockets != "" {
		cfg.Sockets = parseCommaSeparated(sockets)
	}

	// 设置默认 socket 类型
	cfg.SocketTypes = make(map[string]string)

	// 加载配置文件（如果指定）
	if cfg.ConfigFile != "" {
		if err := cfg.loadFromFile(); err != nil {
			fmt.Printf("Error loading config file: %v\n", err)
			os.Exit(1)
		}
	}

	return cfg
}

// parseCommaSeparated 解析逗号分隔的字符串
func parseCommaSeparated(s string) []string {
	if s == "" {
		return []string{}
	}

	var result []string
	for _, item := range strings.Split(s, ",") {
		if trimmed := strings.TrimSpace(item); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

// loadFromFile 从文件加载配置
func (c *Config) loadFromFile() error {
	// TODO: 实现配置文件加载逻辑
	// 这里可以支持 YAML 或 JSON 格式的配置文件
	return nil
}

// Validate 验证配置
func (c *Config) Validate() error {
	if c.Port < 1 || c.Port > 65535 {
		return fmt.Errorf("invalid port: %d", c.Port)
	}

	if len(c.Sockets) == 0 {
		return fmt.Errorf("no uWSGI sockets configured")
	}

	return nil
}
