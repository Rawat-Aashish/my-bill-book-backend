# My Bill Book Backend

Backend foundation for the My Bill Book REST API, built with Go, Gin, GORM, and PostgreSQL.

## Project Structure

- `cmd/api`: application entrypoint
- `internal/config`: environment-based configuration loading and validation
- `internal/database`: GORM PostgreSQL connection setup
- `internal/server`: HTTP server, routes, middleware, and graceful shutdown
- `internal/handler`: HTTP handlers
- `internal/service`: business logic services
- `internal/model`: domain/database models
- `internal/dto`: request and response DTOs
- `internal/common`: shared response helpers and middleware utilities
- `migrations`: SQL migration files placeholder
- `uploads`: local uploads placeholder

## Environment Setup

1. Copy `.env.example` to `.env`
2. Update the PostgreSQL credentials and app configuration

Required variables:

- `APP_NAME`
- `APP_ENV`
- `APP_PORT`
- `APP_READ_TIMEOUT_SECONDS`
- `APP_WRITE_TIMEOUT_SECONDS`
- `APP_SHUTDOWN_TIMEOUT_SECONDS`
- `DB_HOST`
- `DB_PORT`
- `DB_NAME`
- `DB_USER`
- `DB_PASSWORD`
- `DB_SSL_MODE`
- `DB_TIMEZONE`

## Run the Project

```bash
go mod tidy
go run ./cmd/api
```

## Available Endpoint

- `GET /api/v1/health`

## Notes

- This is only the backend base structure.
- Business auth, products, orders, and uploads will be added in later tasks.
- The project uses `.env`-driven configuration only.

