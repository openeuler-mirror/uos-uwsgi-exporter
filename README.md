# uos_uwsgi_exporter

一个用于监控uWSGI应用服务器的Prometheus导出器，支持从uWSGI实例收集性能指标和统计信息。

## 功能特性

- **多协议支持**: 支持Unix socket和TCP连接方式
- **Prometheus集成**: 将uWSGI指标转换为Prometheus格式
- **健康检查**: 提供健康检查接口
- **配置灵活**: 支持命令行参数和配置文件
- **优雅关闭**: 支持信号处理和优雅关闭
- **限流保护**: 内置限流中间件

## 收集的指标

- `uwsgi_listen_queue`: 监听队列长度
- `uwsgi_listen_queue_errors`: 监听队列错误数
- `uwsgi_worker_requests`: Worker处理的请求数
- `uwsgi_worker_exceptions`: Worker异常数
- `uwsgi_app_requests`: 应用处理的请求数

## 项目架构

```
uos_uwsgi_exporter/
├── main.go                 # 程序入口
├── exporter.go             # 导出器主逻辑
├── config/                 # 配置管理
├── internal/               # 内部包
│   ├── server/            # HTTP服务器
│   ├── exporter/          # 导出器核心
│   └── metrics/           # 指标收集和解析
├── pkg/                   # 公共包
│   ├── logger/           # 日志管理
│   ├── ratelimit/        # 限流中间件
│   └── utils/            # 工具函数
└── test/                 # 测试文件
```

## 快速开始

### 构建项目
```bash
make build
```

### 运行项目
```bash
./build/bin/uwsgi-exporter -c config/uwsgi-exporter.yaml
```

### 访问指标
- 指标页面: http://localhost:9070/metrics
- 健康检查: http://localhost:9070/healthz

## 配置说明

配置文件支持以下选项：
- `address`: 监听地址
- `port`: 监听端口
- `metricsPath`: 指标路径
- `sockets`: uWSGI socket配置
- `socket_types`: socket类型配置

## 许可证

MIT License 