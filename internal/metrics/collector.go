// SPDX-FileCopyrightText: 2025 UnionTech Software Technology Co., Ltd.
// SPDX-License-Identifier: MIT

package metrics

import (
	"sync"

	"github.com/prometheus/client_golang/prometheus"

	"uos_uwsgi_exporter/internal/config"
)

// Collector uWSGI指标收集器
type Collector struct {
	config *config.Config
	mu     sync.RWMutex

	// 指标定义
	listenQueue       *prometheus.Desc
	listenQueueErrors *prometheus.Desc
	workerRequests    *prometheus.Desc
	workerExceptions  *prometheus.Desc
	appRequests       *prometheus.Desc
	workerStatus      *prometheus.Desc
}

// NewCollector 创建新的收集器
func NewCollector(cfg *config.Config) *Collector {
	return &Collector{
		config: cfg,
		listenQueue: prometheus.NewDesc(
			"uwsgi_listen_queue",
			"uWSGI监听队列长度",
			[]string{"socket"}, nil,
		),
		listenQueueErrors: prometheus.NewDesc(
			"uwsgi_listen_queue_errors",
			"uWSGI监听队列错误数",
			[]string{"socket"}, nil,
		),
		workerRequests: prometheus.NewDesc(
			"uwsgi_worker_requests",
			"Worker处理的请求数",
			[]string{"socket", "worker_id"}, nil,
		),
		workerExceptions: prometheus.NewDesc(
			"uwsgi_worker_exceptions",
			"Worker异常数",
			[]string{"socket", "worker_id"}, nil,
		),
		appRequests: prometheus.NewDesc(
			"uwsgi_app_requests",
			"应用处理的请求数",
			[]string{"socket", "app_id"}, nil,
		),
		workerStatus: prometheus.NewDesc(
			"uwsgi_worker_status",
			"Worker状态 (1=运行中, 0=停止)",
			[]string{"socket", "worker_id"}, nil,
		),
	}
}

// Describe 实现prometheus.Collector接口
func (c *Collector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.listenQueue
	ch <- c.listenQueueErrors
	ch <- c.workerRequests
	ch <- c.workerExceptions
	ch <- c.appRequests
	ch <- c.workerStatus
}

// Collect 实现prometheus.Collector接口
func (c *Collector) Collect(ch chan<- prometheus.Metric) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	// 收集所有socket的指标
	for _, socket := range c.config.Sockets {
		c.collectSocketMetrics(socket, ch)
	}
}

// collectSocketMetrics 收集单个socket的指标
func (c *Collector) collectSocketMetrics(socket string, ch chan<- prometheus.Metric) {
	// TODO: 实现从uWSGI socket收集指标的逻辑
	// 这里需要连接到uWSGI socket并获取统计信息

	// 示例数据（实际应该从uWSGI获取）
	ch <- prometheus.MustNewConstMetric(
		c.listenQueue,
		prometheus.GaugeValue,
		0.0,
		socket,
	)

	ch <- prometheus.MustNewConstMetric(
		c.listenQueueErrors,
		prometheus.CounterValue,
		0.0,
		socket,
	)

	// Worker指标
	ch <- prometheus.MustNewConstMetric(
		c.workerRequests,
		prometheus.CounterValue,
		0.0,
		socket, "1",
	)

	ch <- prometheus.MustNewConstMetric(
		c.workerExceptions,
		prometheus.CounterValue,
		0.0,
		socket, "1",
	)

	ch <- prometheus.MustNewConstMetric(
		c.workerStatus,
		prometheus.GaugeValue,
		1.0,
		socket, "1",
	)

	// 应用指标
	ch <- prometheus.MustNewConstMetric(
		c.appRequests,
		prometheus.CounterValue,
		0.0,
		socket, "0",
	)
}

// UpdateConfig 更新配置
func (c *Collector) UpdateConfig(cfg *config.Config) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.config = cfg
}
