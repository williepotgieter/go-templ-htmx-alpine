# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Tech Stack

- **Language**: Go 1.25.1
- **Web Framework**: Echo v5
- **Templating**: Templ (compiles `.templ` files to Go code)
- **Logging**: Zerolog with structured logging
- **Architecture**: Hexagonal (ports & adapters)

## Common Commands

### Development
```bash
go run ./main.go          # Run the server (listens on :1323)
go run -v ./main.go       # Run with verbose logging
```

### Building & Compilation
```bash
go build -o app ./main.go  # Build binary
go generate ./...           # Generate code from Templ files
go mod tidy                # Manage dependencies
```

### Code Quality
```bash
go fmt ./...              # Format all files
go vet ./...              # Run Go vet
```

### Testing
```bash
go test ./...             # Run all tests
go test -v ./...          # Run tests with verbose output
go test -cover ./...      # Run tests with coverage
go test -run TestName ./...  # Run single test by name
```

## Project Architecture

The project follows a **hexagonal/ports-and-adapters architecture**:

### Structure
- `cmd/` — Server initialization and entry point
- `internal/domain/ports/` — Port interfaces (contract definitions)
- `internal/adapters/primary/http/` — HTTP adapter implementation
  - `adapter.go` — Echo setup and middleware configuration
  - `routes.go` — HTTP route definitions
  - `handlers.go` — HTTP request handlers
  - `views/` — Templ components and layouts
- `main.go` — Application bootstrap

### Key Patterns

**Ports**: Defined in `internal/domain/ports/` as interfaces (e.g., `Primary` interface)

**Adapters**: Implementations of ports. The HTTP adapter:
- Wraps Echo framework in `httpadapter.New()`
- Sets up middleware (logging, recovery)
- Starts server on port 1323
- Delegates route setup to `setupRoutes()`

**Handlers**: Located in `handlers.go`, receive Echo context and render Templ components

**Views**: Templ files (`.templ`) live in `internal/adapters/primary/http/views/`
- `components/` — Reusable UI components
- `layouts/` — Page layouts
- `pages/` — Full page views
- Templ auto-generates `*_templ.go` files (do not edit these)

### Example Flow
1. HTTP request arrives at a route
2. Handler in `handlers.go` receives it via Echo context
3. Handler calls a Templ component (e.g., `components.Hello(name)`)
4. Component renders to a buffer and returns HTML string
5. Handler responds with rendered HTML

## Templ Notes

- Templ files must be in `views/` subdirectories
- Run `go generate ./...` after modifying `.templ` files to regenerate Go code
- Components are functions that return a `templ.Component`
- Use `component.Render(ctx, writer)` to render a component to output

## Logging

Zerolog is configured in `main.go` with:
- Console output with timestamp in RFC3339 format
- Integration with Echo via `slog-zerolog` adapter
- Accessible to handlers via context (`c.Logger()` in Echo handlers)
