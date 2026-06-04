# Go + Templ + HTMX + Alpine.js

A modern web application starter template combining Go's performance with the simplicity of Templ components, HTMX for dynamic interactions, and Alpine.js for lightweight interactivity.

## Tech Stack

- **Language**: Go 1.25.1
- **Web Framework**: [Echo v5](https://echo.labstack.com/) — fast, minimal HTTP server
- **Templating**: [Templ](https://templ.guide/) — type-safe HTML components in Go
- **Frontend Interactivity**: [HTMX](https://htmx.org/) — access modern browser features directly in HTML
- **Lightweight JS**: [Alpine.js](https://alpinejs.dev/) — minimal JavaScript framework
- **Logging**: [Zerolog](https://github.com/rs/zerolog) — structured, fast logging
- **Architecture**: Hexagonal (Ports & Adapters) — clean, testable separation of concerns

## Quick Start

### Prerequisites

- Go 1.25.1 or later

### Development

```bash
# Clone the repository
git clone https://github.com/williepotgieter/go-templ-htmx-alpine.git
cd go-templ-htmx-alpine

# Install dependencies
go mod download

# Run the server
go run ./main.go
```

The server starts on `http://localhost:1323`

### Building

```bash
# Build a binary
go build -o app ./main.go

# Run the binary
./app
```

## Project Structure

```
.
├── cmd/
│   └── server.go              # Server initialization
├── internal/
│   ├── adapters/
│   │   └── primary/
│   │       └── http/
│   │           ├── adapter.go # Echo setup & middleware
│   │           ├── routes.go  # Route definitions
│   │           ├── handlers.go # HTTP handlers
│   │           └── views/     # Templ components
│   │               ├── components/
│   │               ├── layouts/
│   │               └── pages/
│   └── domain/
│       └── ports/             # Port interfaces
├── main.go                    # Application entry point
├── go.mod                     # Go module definition
├── go.sum                     # Dependency checksums
└── README.md                  # This file
```

## Architecture

This project follows **hexagonal architecture** (ports & adapters) for clean separation of concerns:

### Ports
Interfaces defined in `internal/domain/ports/` that describe contracts between layers. The `Primary` port, for example, defines how the application can be started.

### Adapters
Implementations of ports. The HTTP adapter wraps Echo and implements the `Primary` port, handling:
- Middleware setup (logging, recovery)
- Route registration
- Server lifecycle

### Handlers
Functions in `handlers.go` that process HTTP requests and delegate to Templ components for rendering.

### Views
Templ files (`.templ`) that define reusable UI components:
- **components/** — Atomic, reusable UI components
- **layouts/** — Page layout templates
- **pages/** — Full page views

## Development Workflow

### Running Tests

```bash
# Run all tests
go test ./...

# Run tests with verbose output
go test -v ./...

# Run tests with coverage
go test -cover ./...

# Run a specific test
go test -run TestName ./...
```

### Code Quality

```bash
# Format code
go fmt ./...

# Run Go vet (static analysis)
go vet ./...

# Check for issues
go run honnef.co/go/tools/cmd/staticcheck@latest ./...
```

### Modifying Templates

When you modify or create `.templ` files, regenerate the Go code:

```bash
go generate ./...
```

This creates `*_templ.go` files (do not edit these manually).

## Available Endpoints

### `/hello/:name`
Returns a greeting HTML page.

**Example:**
```bash
curl http://localhost:1323/hello/World
```

## Logging

Logging is configured with Zerolog in `main.go`:

```go
output := zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.RFC3339}
logger = zerolog.New(output).With().Timestamp().Logger()
```

Access the logger in handlers via:
```go
c.Logger().Info().Msg("message")
```

## Environment Variables

Currently, no environment variables are required. The server listens on port `1323` by default.

To customize the port, modify the Echo setup in `internal/adapters/primary/http/adapter.go`.

## Contributing

See [CLAUDE.md](./CLAUDE.md) for detailed development guidelines.

## License

Unlicensed — free to use and modify.
