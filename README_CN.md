# Koda

Koda 是一款开箱即用的微服务开发框架，专为构建高效、可靠的分布式 Web 应用而设计。它深度集成了现代微服务架构中不可或缺的核心组件——从配置管理、结构化日志到全链路监控与流量治理。Koda 旨在通过标准化的最佳实践，让开发者无需繁琐的配置即可直接投入业务开发，快速构建生产级应用。

## 核心特性

- **配置管理**：支持多源配置加载，包括本地文件、ACM (Nacos) 和 MSE，支持动态热更新。
- **可观测性**：
    - **日志**：高性能结构化日志，支持上下文关联。
    - **监控**：内置 Prometheus 指标收集，覆盖 HTTP/gRPC 请求延时、吞吐量等核心指标。
    - **链路追踪**：无缝集成 Jaeger，支持 OpenTracing 标准。
    - **错误追踪**：深度集成 Sentry，支持错误堆栈自动捕获与上报。
- **流量治理**：
    - **自适应限流**：基于 BBR 算法的系统自适应限流。
    - **分布式限流**：支持 Redis 周期限流和令牌桶算法。
- **服务支持**：
    - **HTTP 服务**：基于 Gin 框架封装，集成中间件生态。
    - **gRPC 服务**：基于官方 gRPC-Go 封装，内置拦截器。
    - **数据库支持**：
        - MySQL (基于 GORM)
        - PostgreSQL (基于 GORM)
        - Redis (基于 go-redis)
    - **Profiling**：内置 Pprof 性能分析端点。
- **任务管理**：提供 Worker 接口，便于管理后台任务。

## 安装

```bash
go get github.com/joyant/koda@latest
```

## 环境要求

- Go 1.24+

## 快速开始

本地体验 Koda 的最短路径，是直接使用仓库内置的 HTTP 示例和文件配置启动。

```bash
git clone https://github.com/joyant/koda.git
cd koda
go mod download

export CONFIG_TYPE=file
export CONFIG_FILE=./example/http_server/config/config.toml

go run ./example/http_server
```

Koda 默认会尝试从远程配置中心加载配置。做本地开发时，如果没有准备 ACM 或 MSE，请显式设置 `CONFIG_TYPE=file`。

### HTTP 服务示例

```go
package main

import (
    "github.com/gin-gonic/gin"
    "github.com/joyant/koda"
    "github.com/joyant/koda/server"
    "github.com/joyant/koda/server/xgin"
)

func main() {
    var app koda.Application
    // 初始化应用
    if err := app.Startup(); err != nil {
        panic(err)
    }

    // 注册并启动 HTTP 服务
    app.WithServer(startHTTPServer())
    
    // 运行应用（阻塞直到接收到关闭信号）
    if err := app.Run(); err != nil {
        panic(err)
    }
}

func startHTTPServer() server.Server {
    // 从配置加载 Server 配置
    s := xgin.FromConfig("server").BuildServer()
    
    // 注册路由
    s.Engine.GET("/ping", func(c *gin.Context) {
        c.String(200, "pong")
    })
    return s
}
```

## 配置详解

Koda 采用结构化配置，默认支持 **TOML (推荐)**、YAML 和 JSON 格式。

### 加载方式

设置环境变量 `CONFIG_TYPE` 来指定配置源：

- **本地文件** (`file`):
  使用本地文件作为配置源。
  ```bash
  export CONFIG_TYPE=file
  ```
  默认加载工作目录下的 `config/config.toml`。
  
  你可以通过 `CONFIG_FILE` 环境变量指定自定义配置文件路径：
  ```bash
  export CONFIG_FILE=/path/to/your/config.toml
  ```

- **远程配置中心** (默认):
  如果未设置 `CONFIG_TYPE=file`，Koda 将尝试从远程配置中心加载配置。
  - **MSE**: 如果设置了 `MSE_SERVER_ADDR` 环境变量。
  - **ACM (Nacos)**: 默认行为，需配置 `ACM_ENDPOINT` 等相关环境变量。

### 使用提示

- `profile` 相关端点默认会启动，但默认只监听 `127.0.0.1:9002`；如果要改成公网可访问，请先确认暴露风险。
- 示例中的 `sentry.dsn` 只是占位值，切勿提交真实凭据、Token、私钥或 DSN。
- 首次本地运行时，优先使用文件配置模式，不要直接依赖 ACM/MSE。

### 详细配置项

#### 1. Server 配置 (`server`)

用于配置 HTTP 服务 (基于 Gin)。

| 字段名 | 类型 | 说明 | 默认值 |
| :--- | :--- | :--- | :--- |
| `host` | string | 监听地址 | "" (监听所有接口) |
| `port` | int | 监听端口 | 8080 |
| `mode` | string | 运行模式 (`debug`, `release`, `test`) | `release` |
| `request_timeout` | int | 请求处理超时时间 (秒) | 0 (不超时) |
| `read_timeout` | int | HTTP 读取超时时间 (秒) | 0 |
| `write_timeout` | int | HTTP 写入超时时间 (秒) | 0 |
| `shutdown_timeout` | int | 优雅停机超时时间 (秒) | 30 |
| `disable_metrics` | bool | 是否禁用 Prometheus 监控指标 | false |
| `disable_tracing` | bool | 是否禁用链路追踪 | false |
| `disable_access` | bool | 是否禁用访问日志 | false |
| `slow_query_threshold` | int | 慢请求阈值 (毫秒)，超过此值将记录 warn 日志 | 0 (不记录) |

#### 2. Log 配置 (`log`)

| 字段名 | 类型 | 说明 | 默认值 |
| :--- | :--- | :--- | :--- |
| `level` | string | 日志级别 (`debug`, `info`, `warn`, `error`, `panic`, `fatal`) | `info` |
| `dir` | string | 日志文件存储目录 | `.` |
| `name` | string | 日志文件名 | `app.log` |
| `add_caller` | bool | 是否记录调用行号 | false |
| `caller_skip` | int | 调用栈跳过的层数 | 1 |
| `max_size` | int | 单个日志文件最大尺寸 (MB) | 1000 |
| `max_age` | int | 日志保留最大天数 | 1 |
| `max_backup` | int | 最大保留备份文件数 | 10 |
| `debug` | bool | 是否开启调试模式（开启后日志输出到控制台且带颜色） | false |
| `disable_sentry` | bool | 是否禁用 Sentry 集成 | false |

#### 3. Tracing 配置 (`tracing`)

基于 Jaeger 的链路追踪配置。

| 字段名 | 类型 | 说明 | 默认值 |
| :--- | :--- | :--- | :--- |
| `service-name` | string | 服务名称 | `unknown` |
| `sampler.type` | string | 采样类型 (`const`, `probabilistic`, `ratelimiting`) | `const` |
| `sampler.param` | float | 采样参数 (如 `1` 表示全采样) | `1` |
| `reporter.localAgentHostPort` | string | Jaeger Agent 地址 | `127.0.0.1:6831` |
| `panic_on_error` | bool | 初始化失败是否 Panic | true |

#### 4. Sentry 配置 (`sentry`)

| 字段名 | 类型 | 说明 | 默认值 |
| :--- | :--- | :--- | :--- |
| `dsn` | string | Sentry DSN 地址 | "" |
| `debug` | bool | 是否开启 Sentry SDK 调试日志 | false |
| `attachStacktrace` | bool | 是否自动附加堆栈信息 | false |
| `sampleRate` | float | 事件采样率 (0.0 - 1.0) | 1.0 |
| `tracesSampleRate` | float | 性能追踪采样率 | 0.0 |
| `environment` | string | 环境名称 (`dev`, `prod` 等) | "" |
| `release` | string | 版本号 | `latest` |
| `ignoreErrors` | []string | 忽略的错误消息 (正则匹配) | [] |

#### 5. Profile 配置 (`profile`)

| 字段名 | 类型 | 说明 | 默认值 |
| :--- | :--- | :--- | :--- |
| `host` | string | Profile 服务监听地址 | `127.0.0.1` |
| `port` | uint | Profile 服务监听端口 | `9002` |
| `network` | string | 网络类型 | `tcp` |

#### 6. RateLimiter 配置 (`ratelimiter`)

| 字段名 | 类型 | 说明 | 默认值 |
| :--- | :--- | :--- | :--- |
| `middleware.enable` | bool | 是否开启全局自适应限流中间件 | false |
| `middleware.cpu_threshold` | int | 触发限流的 CPU 阈值 (百分比) | 90 |
| `limiters` | list | 自定义限流规则列表 | [] |

**Limiters 规则配置:**
- `id`: 唯一标识符
- `enable`: 是否启用
- `duration`: 时间窗口 (如 `1s`, `1m`)
- `threshold`: 窗口内允许的请求数

### 完整配置示例 (TOML)

```toml
app_name = "my-awesome-service"

# HTTP 服务配置
[server]
port = 8080
mode = "release"
request_timeout = 10
shutdown_timeout = 30
slow_query_threshold = 500  # 超过500ms视为慢请求

# 聚合监控指标中的 URL 路径参数
[[server.metrics_url_rules]]
pattern = '^(/users/)((\d+))'
replace = '/users/:id'

# 日志配置
[log]
level = "info"
dir = "./logs"
name = "app.log"
add_caller = true
max_size = 500
max_backup = 7
max_age = 30
debug = false              # 生产环境建议关闭

# 链路追踪 (Jaeger)
[tracing]
service-name = "my-service"

[tracing.sampler]
type = "probabilistic"
param = 0.1              # 10% 采样

[tracing.reporter]
localAgentHostPort = "jaeger-agent:6831"

# 错误追踪 (Sentry)
[sentry]
dsn = "https://examplePublicKey@o0.ingest.sentry.io/0"
environment = "production"
release = "v1.0.0"

# 限流配置
[ratelimiter.middleware]
enable = true
cpu_threshold = 85

[[ratelimiter.limiters]]
id = "api_limit"
enable = true
duration = "1s"
threshold = 1000
```

## 许可证

MIT

## 社区

- 贡献指南：`CONTRIBUTING.md`
- 安全策略：`SECURITY.md`
- 支持说明：`SUPPORT.md`
- 行为准则：`CODE_OF_CONDUCT.md`
- 发布说明：`RELEASING.md`
- 变更记录：`CHANGELOG.md`
