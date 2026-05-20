# FinCore Banking Server

This is the backend API for the FinCore Banking app. It uses Go, Gin, GORM, and PostgreSQL.

The API has health check routes, image upload with Cloudinary, and Swagger docs.

## Tech Stack

- Go 1.26.2
- Gin Web Framework
- GORM
- PostgreSQL / Neon PostgreSQL
- Cloudinary
- Swagger UI
- Docker / Docker Compose

## Project Structure

```text
.
├── cmd/server              # App entry point
├── docs                    # Swagger files
├── internal
│   ├── cache               # Cache code
│   ├── config              # App config
│   ├── database            # Database connection
│   ├── integrations        # External services
│   ├── middleware          # HTTP middleware
│   ├── modules             # Feature modules
│   ├── response            # API response helpers
│   └── router              # API routes
├── migrations              # Database migrations
├── Dockerfile
├── docker-compose.yml
├── go.mod
└── go.sum
```

## Getting Started

### Requirements

- Go 1.26.2 or a compatible version
- PostgreSQL database or Neon PostgreSQL
- Cloudinary account
- Docker and Docker Compose, if you want to run with Docker

### Environment Variables

Copy the example file and change the values for your local setup.

Linux/macOS:

```bash
cp .env.example .env
```

Windows PowerShell:

```powershell
Copy-Item .env.example .env
```

The app uses these variables:

```env
APP_ENV=development
APP_PORT=8080

DATABASE_URL=postgresql://USER:PASSWORD@HOST/DBNAME?sslmode=require

CLOUDINARY_CLOUD_NAME=
CLOUDINARY_API_KEY=
CLOUDINARY_API_SECRET=
CLOUDINARY_FOLDER=

CORS_ALLOWED_ORIGINS=http://localhost:4200
```

## Run Locally

Download Go packages:

```bash
go mod download
```

Run the server:

```bash
go run ./cmd/server
```

The API will run at:

```text
http://localhost:8080
```

## Run With Docker

Make sure you have a `.env` file first.

Start the service:

```bash
docker compose up --build
```

Stop the service:

```bash
docker compose down
```

## API Endpoints

| Method | Path | Description |
| --- | --- | --- |
| GET | `/api/health` | Check the server status |
| GET | `/api/health/db` | Check the database connection |
| GET | `/api/v1` | Show the welcome message |
| POST | `/api/uploads/image` | Upload an image to Cloudinary |
| GET | `/swagger/index.html` | Open Swagger UI |

Example image upload:

```bash
curl -X POST http://localhost:8080/api/uploads/image \
  -F "file=@./example.png"
```

## Swagger

Open Swagger UI here:

```text
http://localhost:8080/swagger/index.html
```

If you change API annotations, install `swag` and generate the docs again:

```bash
go install github.com/swaggo/swag/cmd/swag@latest
swag init -g main.go -d cmd/server,internal/modules,internal/response -o docs --parseInternal
```

If Windows PowerShell cannot find the `swag` command, run it with the `GOPATH` path:

```powershell
& "$(go env GOPATH)\bin\swag.exe" init -g main.go -d cmd/server,internal/modules,internal/response -o docs --parseInternal
```

## Development Notes

- `.env` is a local secret file. Do not commit it.
- `.env.example` is a template for environment variables.
- `CORS_ALLOWED_ORIGINS` can have many origins. Use commas, for example: `http://localhost:4200,http://localhost:3000`.
- Docker Compose reads environment values from `.env`.

## Useful Commands

```bash
go test ./...
go fmt ./...
go mod tidy
```

## Development Workflow

For normal development, run:

```bash
go run ./cmd/server
```
