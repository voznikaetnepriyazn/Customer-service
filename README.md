# Customer Service

## Overview

**Customer Service** is a part of BuyerApp, built with the [Fiber](https://github.com/gofiber/fiber) web framework and [PostgreSQL](https://www.postgresql.org/). It provides a complete set of CRUD operations and additional functionality for customer management within a microservices architecture.

The service is designed to be lightweight, performant, and easily extensible, following clean architecture principles.

## Features

- **Create** new customer URL records
- **Read** all customers or a specific customer by ID
- **Update** customer full name by ID
- **Delete** customer records
- **Check existence** of customer URLs
- **CORS** configured for frontend integration (localhost:3001)
- **Environment-based** configuration (local/dev/prod)
- **Structured logging** using slog

## Prerequisites

- [Go 1.21+](https://go.dev/doc/install)
- [PostgreSQL](https://www.postgresql.org/download/) database
- Git (for cloning)

## Installation

1. **Clone the repository:**

   ```bash
   git clone https://github.com/voznikaetnepriyazn/Customer-service
   cd ./Customer
   ```

2. **Install dependencies:**

   ```bash
   go mod tidy
   ```

3. **Set up the environment:**

   Copy the example environment file and configure it:

   ```bash
   cp .env.example .env
   ```

4. **Configure environment variables** (see below).

5. **Run the service:**

   ```bash
   go run cmd/main.go
   ```

   Or build and run the binary:

   ```bash
   go build -o customer-service ./cmd/main.go
   ./customer-service
   ```

## Environment Variables

Create a `.env` file in the project root. Here are the available variables with their defaults:

| Variable | Description | Default |
|---|---|---|
| `APP_ENV` | Environment mode (`local`, `dev`, `prod`) | `local` |
| `DB_HOST` | PostgreSQL host | Required |
| `DB_PORT` | PostgreSQL port | `5432` |
| `DB_USER` | PostgreSQL user | `postgres` |
| `DB_PASSWORD` | PostgreSQL password | Required |
| `DB_NAME` | PostgreSQL database name | Required |
| `HTTP_SERVER_ADDRESS` | Server HTTP address | `localhost:8081` |
| `HTTP_SERVER_TIMEOUT` | Server timeout in nanoseconds | `4000000000` |
| `HTTP_SERVER_IDLE_TIMEOUT` | Server idle timeout in nanoseconds | `6000000000` |

**Example `.env` file:**

```
APP_ENV=local
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=customer_db
HTTP_SERVER_ADDRESS=localhost:8081
```

## API Reference

All endpoints are prefixed with `/api/v1/customer`.

| Method | Endpoint | Description |
|---|---|---|
| `POST` | `/api/v1/customer` | Create a new customer URL. Body: `{ "customer": { "full_name": string, "email": string, "phone": string } }` |
| `GET` | `/api/v1/customer` | Get all customer URLs |
| `GET` | `/api/v1/customer/{id}` | Get a customer URL by UUID |
| `PATCH` | `/api/v1/customer/{id}/fullName` | Update customer full name |
| `DELETE` | `/api/v1/customer/{id}` | Delete a customer URL by UUID |
| `GET` | `/api/v1/customer/{id}/exists` | Check if a customer URL exists |

### Example Requests

**Create customer:**

```bash
curl -X POST http://localhost:8081/api/v1/customer \
  -H "Content-Type: application/json" \
  -d '{"customer":{"full_name":"John Doe","email":"john@example.com","phone":"+1234567890"}}'
```

**Get all customers:**

```bash
curl http://localhost:8081/api/v1/customer
```

**Update customer full name:**

```bash
curl -X PATCH http://localhost:8081/api/v1/customer/{id}/fullName \
  -H "Content-Type: application/json" \
  -d '{"customer":{"full_name":"Jane Doe"}}'
```

## Project Structure

```
Customer/
├── cmd/                  # Entry point
│   └── main.go          # Application bootstrap
├── internal/            # Internal packages
│   ├── config/          # Configuration loading
│   ├── http-server/    # HTTP server and handlers
│   │   └── handlers/   # Route handlers
│   │   |   └── customer/ # Customer-related handlers
│   │   └── middleware/   # Middleware
│   ├── messaging/      # Message queue (RabbitMQ) 
│   │   ├── customer_consumers.go # Order/payment message consumers
│   │   └── rabbitmq.go          # RabbitMQ connection and utilities
│   ├── lib/            # Library utilities
│   │   ├── logger/     # Logger setup
│   │   ├── api/        # API response helpers
│   │   └── decode/     # JSON decoding
│   │   └── validate/   # JSON validation
│   └── storage/        # Storage interface and implementations
│   |   └── postgresql/ # PostgreSQL storage
│   └── models/         # DTO and db structures
├── go.mod              # Go module definition
└── go.sum              # Go module checksums
```

## Available Scripts

- `go run cmd/main.go` - Run the service directly
- `go build -o customer-service ./cmd/main.go` - Build the binary

## Technologies

- **Go** - Core language
- **Fiber v3** - HTTP framework
- **PostgreSQL** - Relational database
- **pgx** - PostgreSQL driver
- **godotenv** - Environment variable loading
- **cleanenv** - Environment configuration parsing
- **slog** - Standard library logging
- **github.com/go-playground/validator/v10** - Data validation
- **github.com/gofiber/fiber/v3/middleware/cors** - CORS support
- **github.com/rabbitmq/amqp091-go** - Message queue broker

## Development

### Adding new endpoints

1. Define the handler in `internal/http-server/handlers/customer/handlers.go`
2. Register the route in `cmd/main.go` via `registerRouter()`
3. Implement the storage method in `internal/storage/postgresql/`
