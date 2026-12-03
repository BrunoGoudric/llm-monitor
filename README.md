# LLM Monitor

An observability platform for Large Language Model (LLM) applications, built with Go and focused on software reliability, performance monitoring, and telemetry.

## Objective

The project aims to provide visibility into LLM operations by monitoring request latency, token consumption, error rates, and service availability.

## Architecture

The application follows a layered architecture, applying software engineering principles such as:

- SOLID principles
- Dependency Injection
- Dependency Inversion
- Separation of Concerns
- Interface-based design
- Provider abstraction

## Technology Stack

**Implemented:**

- Go
- REST API
- Go Standard Library

**Planned:**

- Google Gemini
- OpenTelemetry
- Prometheus
- Grafana
- Docker Compose

## Getting Started

Requirements: Go 1.22 or higher.

Clone the repository and execute:

`go run ./cmd/api`

The application will be available at `http://localhost:8080`.

## API Endpoints

| Method | Endpoint | Description                                 |
| ------ | -------- | ------------------------------------------- |
| GET    | /health  | Service health check                        |
| POST   | /chat    | Generate an LLM response (currently mocked) |

## Automated Testing

The project uses Go's native testing framework and follows the Arrange, Act, Assert (AAA) pattern.

### Current Test Coverage

| Package     | Tests | Statement Coverage |
| ----------- | ----: | -----------------: |
| ChatService |     3 |               100% |

### Tested Scenarios

- Successful prompt execution.
- Empty prompt validation.
- Whitespace-only prompt validation.

### Running Tests

```bash
go test -v ./...
```

### Checking Code Coverage

```bash
go test -cover ./...
```

### Generating an HTML Coverage Report

```bash
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

Unit tests use the MockProvider, avoiding external API dependencies and unnecessary LLM API costs.

## Roadmap

- [x] Environment setup
- [x] REST API development
- [x] Layered architecture
- [ ] Gemini integration
- [ ] OpenTelemetry instrumentation
- [ ] Prometheus integration
- [ ] Grafana dashboards
- [ ] Docker Compose
- [ ] Automated tests
- [ ] Complete documentation

## Project Status

🚧 Under active development.

## Author

Bruno Ferreira — Software Engineer
