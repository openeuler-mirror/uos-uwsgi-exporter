// SPDX-FileCopyrightText: 2025 UnionTech Software Technology Co., Ltd.
// SPDX-License-Identifier: MIT

package utils

import (
	"os"
	"regexp"
)

// SecurityUtils 安全工具类
type SecurityUtils struct {
	sensitivePatterns []*regexp.Regexp
	homeDir           string
	workDir           string
}

// NewSecurityUtils 创建安全工具实例
func NewSecurityUtils() *SecurityUtils {
	su := &SecurityUtils{
		sensitivePatterns: []*regexp.Regexp{
			// 匹配常见的敏感路径模式
			regexp.MustCompile(`(?i)/home/[a-zA-Z0-9._-]+/`),      // /home/username/
			regexp.MustCompile(`(?i)/Users/[a-zA-Z0-9._-]+/`),     // macOS /Users/username/
			regexp.MustCompile(`(?i)/root/`),                      // root用户目录
			regexp.MustCompile(`(?i)/etc/[a-zA-Z0-9._-]+/`),       // /etc/下的配置文件
			regexp.MustCompile(`(?i)/var/log/[a-zA-Z0-9._-]+/`),   // 日志文件路径
			regexp.MustCompile(`(?i)/tmp/[a-zA-Z0-9._-]+/`),       // 临时文件路径
			regexp.MustCompile(`(?i)/opt/[a-zA-Z0-9._-]+/`),       // /opt/下的应用目录
			regexp.MustCompile(`(?i)/usr/local/[a-zA-Z0-9._-]+/`), // /usr/local/下的目录
			regexp.MustCompile(`(?i)/srv/[a-zA-Z0-9._-]+/`),       // /srv/下的服务目录
			regexp.MustCompile(`(?i)/mnt/[a-zA-Z0-9._-]+/`),       // 挂载点目录
			regexp.MustCompile(`(?i)/media/[a-zA-Z0-9._-]+/`),     // 媒体目录
			regexp.MustCompile(`(?i)/run/[a-zA-Z0-9._-]+/`),       // /run/下的运行时目录
			regexp.MustCompile(`(?i)/proc/[a-zA-Z0-9._-]+/`),      // /proc/下的进程信息
			regexp.MustCompile(`(?i)/sys/[a-zA-Z0-9._-]+/`),       // /sys/下的系统信息
		},
	}

	// 获取当前用户家目录
	if home, err := os.UserHomeDir(); err == nil {
		su.homeDir = home
	}

	// 获取当前工作目录
	if wd, err := os.Getwd(); err == nil {
		su.workDir = wd
	}

	return su
}
