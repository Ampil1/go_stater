# go-starter

A minimal Go API starter project with authentication, PostgreSQL, Redis, and Gin.

## Overview

`go-starter` is designed as a clean starting point for building RESTful APIs in Go.
It includes:

- User registration and login
- JWT authentication
- Role-based admin access
- PostgreSQL database integration
- Redis rate limiting
- Gin HTTP router
- Health check endpoint

## Features

- `POST /api/v1/auth/register` — create a new user
- `POST /api/v1/auth/login` — obtain a JWT token
- `GET /api/v1/users/profile` — fetch current user profile
- `PUT /api/v1/users/profile` — update current user profile
- `GET /api/v1/admin/users` — list users (admin only)
- `GET /health` — application status

## Getting Started

### Requirements

- Go 1.22+
- PostgreSQL
- Redis

### Setup

1. Copy or update the `.env` file with your database and Redis credentials.
2. Make sure PostgreSQL and Redis are running.
3. Run the application from the project root:

```bash
go run ./cmd
```

### Environment Variables

The project uses a `.env` file for configuration. Example values are:

```env
APP_ENV=development
APP_PORT=8080
APP_NAME=go-starter

DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=secret
DB_NAME=go_starter
DB_SSL_MODE=disable

REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0

JWT_SECRET=your-super-secret-key-change-in-production
JWT_EXPIRE_HOURS=24

RATE_LIMIT_REQUESTS=100
RATE_LIMIT_DURATION=60
```

### Run

```bash
go run ./cmd
```

## API Documentation

A Swagger/OpenAPI document is available in `docs/swagger.yaml`.
The project also serves a local Swagger UI at:

- `http://localhost:8080/swagger`
- `http://localhost:8080/api/swagger`

The YAML spec is available at:

- `http://localhost:8080/swagger/swagger.yaml`
- `http://localhost:8080/api/swagger/swagger.yaml`

You can also open the file directly in a Swagger viewer such as:

- https://editor.swagger.io

## Notes

- The app uses JWT bearer authentication for protected routes.
- Admin routes require a user with the `admin` role.

## Docs Folder

- `docs/README.md` — documentation guide
- `docs/swagger.yaml` — OpenAPI 3.0 specification for the current API
