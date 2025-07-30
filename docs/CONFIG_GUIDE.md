# uWSGI Exporter 配置指南

## 概述

uWSGI Exporter 提供了灵活的配置方式，支持命令行参数、配置文件和自动配置加载。本文档详细介绍了各种配置选项和使用方法。

## 配置方式

### 1. 命令行参数（最高优先级）

适用于临时测试和简单配置：

```bash
./uos_uwsgi_exporter -port 8080 -sockets "/tmp/uwsgi.sock"
```

### 2. 配置文件（推荐）

适用于生产环境和复杂配置：

```bash
./uos_uwsgi_exporter -config config.yaml
```

### 3. 自动配置加载

当命令行未提供参数时，自动从 `config/example.yaml` 加载：

```bash
./uos_uwsgi_exporter
```

### 4. 混合配置（新功能）

支持命令行参数与默认配置文件混合使用：

```bash
# 使用默认配置，但覆盖端口
./uos_uwsgi_exporter -port 8080

# 使用默认配置，但覆盖多个参数
./uos_uwsgi_exporter -address 127.0.0.1 -log-level debug

# 强制加载默认配置
./uos_uwsgi_exporter -load-default
```

## 配置文件格式

### YAML 格式（推荐）

```yaml
# 服务器配置
server:
  address: "0.0.0.0"
  port: 9070
  metrics_path: "/metrics"

# uWSGI socket 配置
uwsgi:
  sockets:
    - "/tmp/uwsgi.sock"
    - "127.0.0.1:8000"
  socket_types:
    "/tmp/uwsgi.sock": "unix"
    "127.0.0.1:8000": "tcp"

# 日志配置
logging:
  level: "info"
  file: "/var/log/uwsgi-exporter.log"

# 限流配置
rate_limit:
  requests_per_second: 100
```

### JSON 格式

```json
{
  "server": {
    "address": "0.0.0.0",
    "port": 9070,
    "metrics_path": "/metrics"
  },
  "uwsgi": {
    "sockets": ["/tmp/uwsgi.sock"],
    "socket_types": {
      "/tmp/uwsgi.sock": "unix"
    }
  }
}
```

## 配置参数详解

### 服务器配置 (server)

| 参数 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `address` | string | "0.0.0.0" | 监听地址 |
| `port` | int | 9070 | 监听端口 (1-65535) |
| `metrics_path` | string | "/metrics" | Prometheus 指标路径 |

### uWSGI 配置 (uwsgi)

| 参数 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `sockets` | array | [] | uWSGI socket 列表 |
| `socket_types` | object | {} | socket 类型映射 |

### 日志配置 (logging)

| 参数 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `level` | string | "info" | 日志级别 |
| `file` | string | "" | 日志文件路径 |

### 限流配置 (rate_limit)

| 参数 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `requests_per_second` | int | 100 | 每秒请求限制 |

### 命令行参数

| 参数 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `-address` | string | "0.0.0.0" | 监听地址 |
| `-port` | int | 9070 | 监听端口 |
| `-metrics-path` | string | "/metrics" | Prometheus 指标路径 |
| `-config` | string | "" | 配置文件路径 |
| `-sockets` | string | "" | uWSGI socket 列表，逗号分隔 |
| `-log-level` | string | "info" | 日志级别 |
| `-log-file` | string | "" | 日志文件路径 |
| `-rate-limit` | int | 100 | 每秒请求限制 |
| `-load-default` | bool | false | 强制加载默认配置文件 |
| `-version` | bool | false | 显示版本信息 |

## 环境配置示例

### 开发环境

```yaml
server:
  address: "127.0.0.1"
  port: 9070

uwsgi:
  sockets:
    - "/tmp/uwsgi.sock"

logging:
  level: "debug"
  # file: "/tmp/uwsgi-exporter.log"  # 可选

rate_limit:
  requests_per_second: 50
```

### 生产环境

```yaml
server:
  address: "0.0.0.0"
  port: 9070

uwsgi:
  sockets:
    - "/var/run/uwsgi/app1.sock"
    - "/var/run/uwsgi/app2.sock"
  socket_types:
    "/var/run/uwsgi/app1.sock": "unix"
    "/var/run/uwsgi/app2.sock": "unix"

logging:
  level: "info"
  file: "/var/log/uwsgi-exporter.log"

rate_limit:
  requests_per_second: 200
```

### 混合配置环境

```bash
# 使用默认配置，但覆盖特定参数
./uos_uwsgi_exporter -port 8080 -address 127.0.0.1

# 使用默认配置，但覆盖日志级别和限流
./uos_uwsgi_exporter -log-level debug -rate-limit 50

# 使用默认配置，但覆盖socket
./uos_uwsgi_exporter -sockets "/tmp/custom.sock,/tmp/another.sock"
```

### Docker 环境

```yaml
server:
  address: "0.0.0.0"
  port: 9070

uwsgi:
  sockets:
    - "host.docker.internal:8000"  # Docker 容器访问宿主机
  socket_types:
    "host.docker.internal:8000": "tcp"

logging:
  level: "info"

rate_limit:
  requests_per_second: 100
```

## Socket 配置

### Unix Socket

```yaml
uwsgi:
  sockets:
    - "/tmp/uwsgi.sock"
    - "/var/run/uwsgi/app.sock"
  socket_types:
    "/tmp/uwsgi.sock": "unix"
    "/var/run/uwsgi/app.sock": "unix"
```

### TCP Socket

```yaml
uwsgi:
  sockets:
    - "127.0.0.1:8000"
    - "localhost:9000"
  socket_types:
    "127.0.0.1:8000": "tcp"
    "localhost:9000": "tcp"
```

### 混合配置

```yaml
uwsgi:
  sockets:
    - "/tmp/uwsgi.sock"      # Unix socket
    - "127.0.0.1:8000"      # TCP socket
    - "/var/run/app.sock"   # Unix socket
  socket_types:
    "/tmp/uwsgi.sock": "unix"
    "127.0.0.1:8000": "tcp"
    "/var/run/app.sock": "unix"
```

## 配置验证

程序启动时会自动验证配置：

```bash
# 配置验证错误示例
Error: invalid port: 70000
Error: no uWSGI sockets configured
Error: invalid log level: invalid_level
Error: rate limit must be positive: 0
```

## 故障排除

### 常见配置问题

1. **配置文件不存在**
   ```
   Warning: Could not load default config file config/example.yaml: config file not found
   ```
   - 确保配置文件路径正确
   - 检查文件权限

2. **配置文件格式错误**
   ```
   Error loading configuration: failed to parse YAML config
   ```
   - 检查 YAML 语法
   - 使用在线 YAML 验证工具

3. **配置验证失败**
   ```
   Error: invalid port: 70000
   ```
   - 检查参数值是否在有效范围内
   - 确保必需参数已配置

### 调试技巧

1. **使用 debug 日志级别**
   ```yaml
   logging:
     level: "debug"
   ```

2. **检查配置加载**
   ```bash
   ./uos_uwsgi_exporter -version
   ```

3. **验证配置文件**
   ```bash
   # 使用在线工具验证 YAML
   # 或使用 Python 验证
   python -c "import yaml; yaml.safe_load(open('config.yaml'))"
   ```

## 最佳实践

1. **使用配置文件**: 生产环境建议使用配置文件而不是命令行参数
2. **明确指定 socket 类型**: 避免依赖自动检测
3. **设置合适的日志级别**: 生产环境使用 info，调试时使用 debug
4. **配置日志文件**: 生产环境必须指定日志文件路径
5. **合理设置限流**: 根据服务器性能调整限流配置
6. **备份配置文件**: 定期备份重要的配置文件
7. **版本控制**: 将配置文件纳入版本控制

## 相关文件

- `config/example.yaml` - 默认配置文件
- `config/quickstart.yaml` - 快速开始配置
- `config/production.yaml` - 生产环境配置
- `README.md` - 项目说明文档 