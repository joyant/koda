# Contributing to Koda

Thank you for your interest in contributing to Koda! We welcome contributions from everyone.

## How to Contribute

1.  **Fork the repository** on GitHub.
2.  **Clone the project** to your own machine.
3.  **Commit changes** to your own branch.
4.  **Push your work** back up to your fork.
5.  **Submit a Pull Request** so that we can review your changes.

## Development Setup

1.  Ensure you have [Go](https://golang.org/doc/install) installed (version 1.24+).
2.  Clone the repository:
    ```bash
    git clone https://github.com/joyant/koda.git
    cd koda
    ```
3.  Install dependencies:
    ```bash
    go mod download
    ```

## Local Example Setup

Koda defaults to loading configuration from a remote configuration center unless `CONFIG_TYPE=file` is set.

To run the bundled HTTP example locally, use the file-based configuration explicitly:

```bash
export CONFIG_TYPE=file
export CONFIG_FILE=./example/http_server/config/config.toml
go run ./example/http_server
```

## Running Tests

We use the standard Go testing framework.

```bash
go test ./...
```

## Linting

We use `golangci-lint` for linting. Please ensure your code passes the linter before submitting a PR.

```bash
golangci-lint run
```

## Code Style

- Follow the [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments).
- Use `go fmt` to format your code.

## Reporting Issues

If you find a bug or have a feature request, please open an issue on GitHub.

## Security Reports

Please do not report security vulnerabilities in public issues. Follow the process documented in `SECURITY.md`.

## Support

For usage questions and troubleshooting, please use the support guidance documented in `SUPPORT.md`.
