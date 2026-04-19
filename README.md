# Koda

Koda is an out-of-the-box microservice framework designed for building efficient and reliable distributed web applications. It deeply integrates essential components required for modern microservice architecture—ranging from configuration management and structured logging to full-stack observability and traffic governance. Koda aims to empower developers to focus on business logic by providing standardized best practices, enabling the rapid development of production-ready applications without the hassle of complex setup.

## Key Features

- **Configuration Management**: Supports multiple configuration sources including local files, ACM (Nacos), and MSE, with support for dynamic hot-reloading.
- **Observability**:
    - **Logging**: High-performance structured logging with context support.
    - **Metrics**: Built-in Prometheus metrics collection covering core metrics like HTTP/gRPC latency and throughput.
    - **Tracing**: Seamless integration with Jaeger, supporting OpenTracing standards.
    - **Error Tracking**: Deep integration with Sentry for automatic error stack capture and reporting.
- **Traffic Governance**:
    - **Adaptive Rate Limiting**: System adaptive rate limiting based on the BBR algorithm.
    - **Distributed Rate Limiting**: Support for Redis period limiting and Token Bucket algorithms.
- **Service Support**:
    - **HTTP Server**: Encapsulated based on the Gin framework, integrating the middleware ecosystem.
    - **gRPC Server**: Encapsulated based on the official gRPC-Go, with built-in interceptors.
    - **Database Support**:
        - MySQL (based on GORM)
        - PostgreSQL (based on GORM)
        - Redis (based on go-redis)
    - **Profiling**: Built-in Pprof performance analysis endpoint.
- **Task Management**: Provides a Worker interface for managing background tasks.

## Installation

```bash
go get github.com/joyant/koda@latest
```

## Requirements

- Go 1.24+

## Quick Start

The easiest way to try Koda locally is to run the bundled HTTP example with file-based configuration.

```bash
git clone https://github.com/joyant/koda.git
cd koda
go mod download

export CONFIG_TYPE=file
export CONFIG_FILE=./example/http_server/config/config.toml

go run ./example/http_server
```

By default, Koda tries to load configuration from a remote configuration center. For local development, explicitly set `CONFIG_TYPE=file` unless you have ACM or MSE configured.

### HTTP Server Example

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
    // Initialize the application
    if err := app.Startup(); err != nil {
        panic(err)
    }

    // Register and start the HTTP server
    app.WithServer(startHTTPServer())
    
    // Run the application (blocks until a shutdown signal is received)
    if err := app.Run(); err != nil {
        panic(err)
    }
}

func startHTTPServer() server.Server {
    // Load Server configuration from config
    s := xgin.FromConfig("server").BuildServer()
    
    // Register routes
    s.Engine.GET("/ping", func(c *gin.Context) {
        c.String(200, "pong")
    })
    return s
}
```

## Configuration Details

Koda uses structured configuration and supports **TOML (Recommended)**, YAML, and JSON formats by default.

### Loading Configuration

Set the `CONFIG_TYPE` environment variable to specify the configuration source:

- **Local File** (`file`):
  Use a local file as the configuration source.
  ```bash
  export CONFIG_TYPE=file
  ```
  By default, it loads `config/config.toml` from the working directory.
  
  You can specify a custom configuration file path using the `CONFIG_FILE` environment variable:
  ```bash
  export CONFIG_FILE=/path/to/your/config.toml
  ```

- **Remote Configuration Center** (Default):
  If `CONFIG_TYPE=file` is not set, Koda will attempt to load configuration from a remote configuration center.
  - **MSE**: If the `MSE_SERVER_ADDR` environment variable is set.
  - **ACM (Nacos)**: Default behavior; requires configuration of `ACM_ENDPOINT` and other related environment variables.

### Operational Notes

- `profile` endpoints are enabled unless disabled explicitly and bind to `127.0.0.1:9002` by default; review exposure before changing that for public networks.
- `sentry.dsn` in the example is a placeholder. Never commit real credentials, DSNs, tokens, or private keys.
- For first-time local runs, prefer the file-based example configuration over ACM/MSE.

### Configuration Items

#### 1. Server Configuration (`server`)

Used to configure the HTTP service (based on Gin).

| Field Name | Type | Description | Default Value |
| :--- | :--- | :--- | :--- |
| `host` | string | Listening address | "" (listens on all interfaces) |
| `port` | int | Listening port | 8080 |
| `mode` | string | Run mode (`debug`, `release`, `test`) | `release` |
| `request_timeout` | int | Request handling timeout (seconds) | 0 (no timeout) |
| `read_timeout` | int | HTTP read timeout (seconds) | 0 |
| `write_timeout` | int | HTTP write timeout (seconds) | 0 |
| `shutdown_timeout` | int | Graceful shutdown timeout (seconds) | 30 |
| `disable_metrics` | bool | Whether to disable Prometheus metrics | false |
| `disable_tracing` | bool | Whether to disable distributed tracing | false |
| `disable_access` | bool | Whether to disable access logs | false |
| `slow_query_threshold` | int | Slow request threshold (milliseconds); warns if exceeded | 0 (no logging) |

#### 2. Log Configuration (`log`)

| Field Name | Type | Description | Default Value |
| :--- | :--- | :--- | :--- |
| `level` | string | Log level (`debug`, `info`, `warn`, `error`, `panic`, `fatal`) | `info` |
| `dir` | string | Log file storage directory | `.` |
| `name` | string | Log filename | `app.log` |
| `add_caller` | bool | Whether to record the caller line number | false |
| `caller_skip` | int | Number of stack frames to skip | 1 |
| `max_size` | int | Max size of a single log file (MB) | 1000 |
| `max_age` | int | Max days to retain logs | 1 |
| `max_backup` | int | Max number of backup files to retain | 10 |
| `debug` | bool | Whether to enable debug mode (console output with color) | false |
| `disable_sentry` | bool | Whether to disable Sentry integration | false |

#### 3. Tracing Configuration (`tracing`)

Configuration for Jaeger-based distributed tracing.

| Field Name | Type | Description | Default Value |
| :--- | :--- | :--- | :--- |
| `service-name` | string | Service name | `unknown` |
| `sampler.type` | string | Sampler type (`const`, `probabilistic`, `ratelimiting`) | `const` |
| `sampler.param` | float | Sampler parameter (e.g., `1` for full sampling) | `1` |
| `reporter.localAgentHostPort` | string | Jaeger Agent address | `127.0.0.1:6831` |
| `panic_on_error` | bool | Whether to panic on initialization failure | true |

#### 4. Sentry Configuration (`sentry`)

| Field Name | Type | Description | Default Value |
| :--- | :--- | :--- | :--- |
| `dsn` | string | Sentry DSN address | "" |
| `debug` | bool | Whether to enable Sentry SDK debug logs | false |
| `attachStacktrace` | bool | Whether to automatically attach stack traces | false |
| `sampleRate` | float | Event sampling rate (0.0 - 1.0) | 1.0 |
| `tracesSampleRate` | float | Performance tracing sampling rate | 0.0 |
| `environment` | string | Environment name (`dev`, `prod`, etc.) | "" |
| `release` | string | Version number | `latest` |
| `ignoreErrors` | []string | Ignored error messages (regex matching) | [] |

#### 5. Profile Configuration (`profile`)

| Field Name | Type | Description | Default Value |
| :--- | :--- | :--- | :--- |
| `host` | string | Profile server listening address | `127.0.0.1` |
| `port` | uint | Profile server listening port | `9002` |
| `network` | string | Network type | `tcp` |

#### 6. RateLimiter Configuration (`ratelimiter`)

| Field Name | Type | Description | Default Value |
| :--- | :--- | :--- | :--- |
| `middleware.enable` | bool | Whether to enable global adaptive rate limiting middleware | false |
| `middleware.cpu_threshold` | int | CPU threshold percentage to trigger rate limiting | 90 |
| `limiters` | list | List of custom rate limiting rules | [] |

**Limiters Rule Configuration:**
- `id`: Unique identifier
- `enable`: Whether to enable
- `duration`: Time window (e.g., `1s`, `1m`)
- `threshold`: Allowed number of requests within the window

### Full Configuration Example (TOML)

```toml
app_name = "my-awesome-service"

# HTTP Server Configuration
[server]
port = 8080
mode = "release"
request_timeout = 10
shutdown_timeout = 30
slow_query_threshold = 500  # Requests over 500ms are considered slow

# URL path parameters in aggregated metrics
[[server.metrics_url_rules]]
pattern = '^(/users/)((\d+))'
replace = '/users/:id'

# Log Configuration
[log]
level = "info"
dir = "./logs"
name = "app.log"
add_caller = true
max_size = 500
max_backup = 7
max_age = 30
debug = false              # Recommended to disable in production

# Distributed Tracing (Jaeger)
[tracing]
service-name = "my-service"

[tracing.sampler]
type = "probabilistic"
param = 0.1              # 10% sampling

[tracing.reporter]
localAgentHostPort = "jaeger-agent:6831"

# Error Tracking (Sentry)
[sentry]
dsn = "https://examplePublicKey@o0.ingest.sentry.io/0"
environment = "production"
release = "v1.0.0"

# Rate Limiting Configuration
[ratelimiter.middleware]
enable = true
cpu_threshold = 85

[[ratelimiter.limiters]]
id = "api_limit"
enable = true
duration = "1s"
threshold = 1000
```

## License

MIT

## Community

- Contribution guide: `CONTRIBUTING.md`
- Security policy: `SECURITY.md`
- Support guide: `SUPPORT.md`
- Code of conduct: `CODE_OF_CONDUCT.md`
- Release guide: `RELEASING.md`
- Changelog: `CHANGELOG.md`
