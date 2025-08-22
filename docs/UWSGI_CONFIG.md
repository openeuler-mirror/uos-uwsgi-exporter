# uWSGI 配置指南

本文档说明如何配置 uWSGI 应用服务器以支持统计信息收集，供 uWSGI Exporter 使用。

## 1. 基本统计配置

### 1.1 启用统计接口

在 uWSGI 配置文件中添加以下配置项：

```ini
# 启用统计接口
stats = /tmp/uwsgi.sock
# 或者使用 TCP 端口
# stats = :8000

# 启用 JSON 格式的统计信息
stats-http = true

# 设置统计信息刷新间隔（秒）
stats-http-json = true
```

### 1.2 命令行方式

```bash
uwsgi --stats /tmp/uwsgi.sock --stats-http --stats-http-json
```

## 2. 详细配置示例

### 2.1 完整配置文件示例

```ini
[uwsgi]
# 应用配置
module = app:app
callable = app
master = true
processes = 4
threads = 2

# 监听配置
http = :8080
socket = /tmp/uwsgi.sock

# 统计配置
stats = /tmp/uwsgi.sock
stats-http = true
stats-http-json = true

# 日志配置
logto = /var/log/uwsgi.log
log-date = true

# 进程管理
pidfile = /tmp/uwsgi.pid
vacuum = true
die-on-term = true

# 性能优化
buffer-size = 32768
post-buffering = 4096
max-requests = 1000
harakiri = 30
```

### 2.2 多应用配置

```ini
[uwsgi]
# 主配置
master = true
processes = 4
threads = 2

# 统计接口
stats = /tmp/uwsgi.sock
stats-http = true
stats-http-json = true

# 应用1
mount = /app1 = app1.py
callable = app

# 应用2
mount = /app2 = app2.py
callable = app

# 应用3
mount = /app3 = app3.py
callable = app
```

## 3. 统计信息访问

### 3.1 Unix Socket 方式

```bash
# 连接到 Unix socket
echo "stats" | nc -U /tmp/uwsgi.sock

# 或者使用 socat
echo "stats" | socat - UNIX-CONNECT:/tmp/uwsgi.sock
```

### 3.2 HTTP 方式

```bash
# 如果启用了 stats-http
curl http://localhost:8000/stats

# 或者使用 wget
wget -qO- http://localhost:8000/stats
```

## 4. 统计信息格式

### 4.1 JSON 格式示例

```json
{
  "version": "2.0.20",
  "listen_queue": 0,
  "listen_queue_errors": 0,
  "signal_queue": 0,
  "load": 0,
  "pid": 12345,
  "uid": 1000,
  "gid": 1000,
  "cores": 4,
  "workers": [
    {
      "id": 1,
      "pid": 12346,
      "requests": 1000,
      "exceptions": 0,
      "status": "idle",
      "rss": 20480,
      "vsz": 102400,
      "running_time": 3600,
      "last_spawn": 1640995200,
      "respawn_count": 0,
      "harakiri_count": 0,
      "signals": 0,
      "signal_queue": 0,
      "cheap": false,
      "busy": false,
      "accepting": true,
      "delta_requests": 0,
      "weight": 1,
      "avg_rt": 50,
      "tx": 1024000,
      "rx": 512000,
      "qlen": 0,
      "qlen_errors": 0,
      "qlen_max": 100,
      "qlen_max_errors": 0
    }
  ],
  "apps": [
    {
      "id": 0,
      "modifier1": 0,
      "mount_point": "/",
      "startup_time": 1640995200,
      "requests": 1000,
      "exceptions": 0,
      "chdir": "/var/www/app",
      "script": "app.py",
      "callable": "app",
      "master_pid": 12345,
      "worker_pid": 12346
    }
  ],
  "cache": {
    "default": {
      "keys": 100,
      "hits": 950,
      "misses": 50
    }
  },
  "locks": {
    "default": {
      "count": 0
    }
  }
}
```

## 5. 安全配置

### 5.1 限制统计接口访问

```ini
# 只允许本地访问
stats = 127.0.0.1:8000

# 或者使用 Unix socket 并设置权限
stats = /tmp/uwsgi.sock
chmod-socket = 600
```

### 5.2 认证保护

```ini
# 如果使用 HTTP 统计接口，可以添加基本认证
stats-http = true
stats-http-json = true
# 注意：uWSGI 本身不提供认证，建议使用反向代理
```

## 6. 监控配置

### 6.1 与 uWSGI Exporter 集成

在 uWSGI Exporter 配置文件中指定统计接口：

```yaml
uwsgi:
  sockets:
    - "/tmp/uwsgi.sock"           # Unix socket
    - "127.0.0.1:8000"           # TCP 端口
  
  socket_types:
    "/tmp/uwsgi.sock": "unix"
    "127.0.0.1:8000": "tcp"
```

### 6.2 Prometheus 配置

```yaml
scrape_configs:
  - job_name: 'uwsgi'
    static_configs:
      - targets: ['localhost:9070']
    metrics_path: /metrics
    scrape_interval: 15s
```

## 7. 故障排除

### 7.1 常见问题

1. **统计接口无法访问**
   - 检查 uWSGI 是否正在运行
   - 验证 socket 文件权限
   - 确认配置文件中启用了统计功能

2. **统计信息为空**
   - 检查 uWSGI 日志
   - 确认应用已正确加载
   - 验证统计接口配置

3. **权限问题**
   - 检查 socket 文件所有者
   - 确认运行用户有访问权限
   - 使用 `chmod` 调整权限

### 7.2 调试命令

```bash
# 检查 uWSGI 进程
ps aux | grep uwsgi

# 检查 socket 文件
ls -la /tmp/uwsgi.sock

# 测试统计接口
echo "stats" | nc -U /tmp/uwsgi.sock

# 查看 uWSGI 日志
tail -f /var/log/uwsgi.log
```

## 8. 性能考虑

### 8.1 统计信息收集频率

- 建议设置合理的收集间隔（15-30秒）
- 避免过于频繁的统计信息请求
- 监控统计接口的性能影响

### 8.2 资源使用

- 统计信息会增加少量 CPU 和内存开销
- 在生产环境中监控资源使用情况
- 根据实际需求调整统计详细程度

## 9. 最佳实践

1. **生产环境配置**
   - 使用 Unix socket 而不是 TCP 端口
   - 设置适当的文件权限
   - 配置日志轮转

2. **监控策略**
   - 设置合理的告警阈值
   - 监控关键指标（请求数、异常数、内存使用）
   - 定期检查统计接口可用性

3. **安全建议**
   - 限制统计接口访问范围
   - 使用防火墙规则保护
   - 定期审查访问权限

## 10. 参考资源

- [uWSGI 官方文档](https://uwsgi-docs.readthedocs.io/)
- [uWSGI 统计接口文档](https://uwsgi-docs.readthedocs.io/en/latest/StatsServer.html)
- [Prometheus 监控最佳实践](https://prometheus.io/docs/practices/) 