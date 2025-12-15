# User API

Production-ready REST API built with Go, GoFiber, PostgreSQL, SQLC, Uber Zap, and go-playground/validator.

## Project Structure

```
├── cmd/server/main.go
├── config/config.go
├── db/
│   ├── migrations/001_create_users.sql
│   └── sqlc/
│       ├── sqlc.yaml
│       ├── queries.sql
│       ├── db.go
│       └── models.go
├── internal/
│   ├── handler/user_handler.go
│   ├── repository/user_repository.go
│   ├── service/user_service.go
│   ├── service/user_service_test.go
│   ├── routes/routes.go
│   ├── middleware/request_id.go
│   ├── models/user.go
│   └── logger/zap.go
├── docker-compose.yml
├── Dockerfile
├── go.mod
└── go.sum
```

## Setup

### Prerequisites

- Go 1.23+
- PostgreSQL 15+
- Docker & Docker Compose (optional)

### Quick Start with Docker

```bash
docker-compose up -d
go mod download
go run cmd/server/main.go
```

### Manual Setup

1. Create PostgreSQL database:
```bash
psql -U postgres -c "CREATE DATABASE users_db;"
```

2. Run migrations:
```bash
psql -U postgres -d users_db -f db/migrations/001_create_users.sql
```

3. Install dependencies:
```bash
go mod download
```

4. Run server:
```bash
DB_HOST=localhost DB_PORT=5432 DB_USER=postgres DB_PASSWORD=postgres DB_NAME=users_db SERVER_PORT=3000 go run cmd/server/main.go
```

## API Endpoints

### Create User
```bash
curl -X POST http://localhost:3000/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice","dob":"1990-05-10"}'
```

### Get User
```bash
curl http://localhost:3000/users/1
```

### List Users
```bash
curl http://localhost:3000/users
```

### Update User
```bash
curl -X PUT http://localhost:3000/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"Bob","dob":"1985-03-20"}'
```

### Delete User
```bash
curl -X DELETE http://localhost:3000/users/1
```

## Features

- ✅ Clean architecture with separation of concerns
- ✅ PostgreSQL with SQLC for type-safe queries
- ✅ Uber Zap structured logging with request tracking
- ✅ Request ID middleware for request tracing
- ✅ Request duration logging
- ✅ Input validation with go-playground/validator
- ✅ Proper HTTP status codes
- ✅ Age calculated dynamically from DOB
- ✅ Unit tests for age calculation
- ✅ Docker support

## Testing

Run age calculation tests:
```bash
go test ./internal/service -v
```

## Build

```bash
go build -o server cmd/server/main.go
```

## Configuration

Environment variables:
- `DB_HOST` (default: localhost)
- `DB_PORT` (default: 5432)
- `DB_USER` (default: postgres)
- `DB_PASSWORD` (default: postgres)
- `DB_NAME` (default: users_db)
- `SERVER_PORT` (default: 3000)
