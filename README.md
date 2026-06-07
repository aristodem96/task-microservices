# Task Microservices

A learning project: two **Go** microservices communicating over HTTP, each with its own **MySQL** database, fully containerized with **Docker**.

Built to learn Go and microservice architecture (coming from a PHP background).

## Architecture

```
┌─────────────────┐     HTTP GET /users/{id}     ┌─────────────────┐
│  task-service   │ ───────────────────────────▶ │  user-service   │
│  :8080          │ ◀─────────────────────────── │  :8081          │
│  + MySQL        │         200 / 404            │  + MySQL        │
└─────────────────┘                              └─────────────────┘
```

- **task-service** — CRUD for tasks. When creating a task, it verifies via user-service that the owner (`user_id`) actually exists.
- **user-service** — CRUD for users.
- Each service has its **own MySQL database** (database-per-service principle).
- Services talk to each other over HTTP inside the Docker network, by service name.

## Tech stack

- Go (standard library `net/http`, no frameworks)
- MySQL 8.0
- Docker + Docker Compose

## Getting started

```bash
docker compose up -d --build
```

- task-service: http://localhost:8080
- user-service: http://localhost:8081

Stop with `docker compose down` (add `-v` to also remove database volumes).

## Endpoints

### task-service (:8080)

| Method | Path         | Description    |
|--------|--------------|----------------|
| GET    | /tasks       | list tasks     |
| POST   | /tasks       | create a task  |
| GET    | /tasks/{id}  | get one task   |
| PUT    | /tasks/{id}  | update a task  |
| DELETE | /tasks/{id}  | delete a task  |

### user-service (:8081)

| Method | Path         | Description     |
|--------|--------------|-----------------|
| GET    | /users       | list users      |
| POST   | /users       | create a user   |
| GET    | /users/{id}  | get one user    |
| PUT    | /users/{id}  | update a user   |
| DELETE | /users/{id}  | delete a user   |

## Examples

```bash
# list users
curl localhost:8081/users

# create a task for an existing user -> 201 Created
curl -X POST localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{"title":"New task","user_id":1}'

# create a task for a non-existent user -> 400 Bad Request
# (task-service asks user-service and gets a 404)
curl -X POST localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{"title":"Ghost","user_id":999}'
```

## What's implemented

- REST CRUD using only the Go standard library
- Three-layer architecture: handlers -> repository -> MySQL
- Domain errors mapped to proper HTTP status codes (404, 409, 400, 503)
- Inter-service HTTP call (task -> user) with a request timeout
- Graceful handling when the dependent service is unavailable
- Full containerization with Docker Compose

## Project structure

```
task-microservices/
├── docker-compose.yml      # orchestrates both services and databases
├── task-service/           # tasks API (Go + MySQL)
└── user-service/           # users API (Go + MySQL)
```