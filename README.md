# Event Management API

A simple Event Management REST API built with Go, Fiber, and MongoDB. Provides user registration/login (JWT), event creation, joining/leaving events, and listing user events.

## Project Structure

- `main.go` — application entrypoint (env loading, DB connect, start Fiber)
- `db/mongo.go` — MongoDB connection and global `Database` variable
- `routes/routes.go` — route registration and middleware application
- `handlers/` — HTTP handlers (`auth.go`, `event.go`)
- `models/` — data models (`user.go`, `event.go`)
- `middlewares/` — auth middleware (`auth.go`) for JWT validation
- `utils/` — helpers (`hash.go`, `token.go`)
- `Dockerfile` — image build for the app
- `docker-compose.yml` — compose file with `mongo` and `app` services
- `postman_collection.json` — Postman collection covering endpoints and edge cases
- `.env.example` — example environment variables

## Requirements

- Go 1.20+ (1.21 recommended)
- MongoDB (local) or a MongoDB Atlas connection string
- (Optional) Docker & Docker Compose to run services in containers

## Environment

Copy `.env.example` to `.env` and modify as needed. Example variables:

- `MONGO_URI` — e.g. `mongodb://localhost:27017` or Atlas connection string
- `JWT_SECRET` — secret for signing JWTs
- `PORT` — port to bind the HTTP server (default `8080`)

If using MongoDB Atlas, ensure your cluster allows connections from your IP and your connection string points to a database named `eventdb` (or update `db/mongo.go`).

## Run Locally (without Docker)

1. Ensure MongoDB is reachable (local or Atlas). Set environment variables in `.env`.
2. Run:

```bash
set -o allexport && source .env && set +o allexport
go run main.go
```

The server will be available at `http://localhost:8080`.

## Run with Docker Compose

1. Install Docker Desktop on macOS.
2. From the project root run:

```bash
docker compose up --build -d
```

This starts a MongoDB instance on port `27017` and the app on port `8080` (mapped to container port `8080`).

Notes:
- `.env` values are injected into the `app` service. If using Atlas, set `MONGO_URI` accordingly before bringing up the stack.

## API Overview

Base URL: `http://localhost:8080`

Public endpoints:

- `POST /api/register` — register user. Body: `{username,email,password}`
- `POST /api/login` — login. Body: `{email,password}`

Protected endpoints (require `Authorization: Bearer <token>`):

- `GET /api/me` — get current user
- `POST /api/events` — create event
- `GET /api/events/:id` — get event
- `PUT /api/events/:id` — update event (creator only)
- `DELETE /api/events/:id` — delete event (creator only)
- `POST /api/events/:id/join` — join event
- `POST /api/events/:id/leave` — leave event
- `GET /api/my-events` — list created and joined events

## Postman Collection

Import `postman_collection.json` into Postman. The collection includes positive flows and edge cases (400, 401 scenarios). Use environment variables `token`, `eventId`, `fullEventId` as needed.

## Testing a quick registration

```bash
curl -X POST http://localhost:8080/api/register \
  -H "Content-Type: application/json" \
  -d '{"username":"alice","email":"alice@example.com","password":"password123"}'
```

Response will include an `id` and `token`. Use `token` in `Authorization` header for protected endpoints.

## Next steps

- (Optional) Add more tests and CI workflow
- (Optional) Use migrations or schema validation for collections

---
Generated and updated by the project maintainer.
# Etkinlik Yönetimi API (Go Fiber + MongoDB)

Basit bir etkinlik yönetimi RESTful API'si.

Özellikler:
- Kullanıcı kayıt / giriş (JWT)
- Etkinlik oluşturma, düzenleme, silme (sadece owner)
- Etkinliklere katılma / ayrılma (capacity kontrolü, çift katılım engeli)
- Kullanıcının oluşturduğu ve katıldığı etkinlikleri listeleme

Environment variables (örnek `.env`):

MONGO_URI - MongoDB connection string
JWT_SECRET - JWT secret
PORT - server port (optional, default 8080)

Başlatma:

1. Go mod yükle

```bash
go mod tidy
go run ./
```

2. API endpoints için Postman koleksiyonu: `postman_collection.json` dosyasına bakın.
