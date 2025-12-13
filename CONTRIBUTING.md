# Contributing to JustStorage Go SDK

Thank you for your interest in contributing to the JustStorage Go SDK!

## Development Setup

1. Clone the repository
2. Navigate to the SDK directory: `cd go-sdk`
3. Install dependencies: `go mod download`
4. Run tests: `go test ./...`
5. Run linters: `golangci-lint run` (if installed)

## Code Style

- Follow [Effective Go](https://go.dev/doc/effective_go) guidelines
- Use `gofmt` for formatting
- Follow standard Go naming conventions
- Add comments for exported functions and types
- Keep functions focused and small

## Testing

- Write tests for all new functionality
- Use table-driven tests where appropriate
- Test error cases
- Use `httptest` for HTTP client testing

## Pull Request Process

1. Create a feature branch
2. Make your changes
3. Add tests
4. Update documentation
5. Ensure all tests pass
6. Submit a pull request

## Code Review

- All code must be reviewed before merging
- Address review comments promptly
- Keep PRs focused and reasonably sized

