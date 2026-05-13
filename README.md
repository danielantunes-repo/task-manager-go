# Task Manager API

REST API em Go para gerenciamento de tarefas. Stack: Gin + GORM + Postgres + JWT.

## Stack
- Go 1.23+
- Gin (HTTP)
- GORM (ORM) com Postgres 16
- JWT HS256 + bcrypt
- golang-migrate
- log/slog estruturado
- testcontainers-go (testes integração)
- Docker multi-stage + docker-compose

## Quickstart (dev local)

```bash
cp .env.example .env
docker compose up -d postgres
make migrate-up
make run
```

API em http://localhost:8080. Veja `docs/superpowers/specs/` para o design.

## Quickstart (Docker completo)

```bash
docker compose up -d
make migrate-up
curl http://localhost:8080/healthz
```

## Endpoints principais

| Método | Path                                       | Auth |
|--------|--------------------------------------------|------|
| POST   | /api/v1/auth/register                      | -    |
| POST   | /api/v1/auth/login                         | -    |
| GET    | /api/v1/users/me                           | sim  |
| PATCH  | /api/v1/users/me                           | sim  |
| GET    | /api/v1/projects                           | sim  |
| POST   | /api/v1/projects                           | sim  |
| GET    | /api/v1/projects/:projectID                | sim  |
| PATCH  | /api/v1/projects/:projectID                | sim  |
| DELETE | /api/v1/projects/:projectID                | sim  |
| GET    | /api/v1/projects/:projectID/tasks          | sim  |
| POST   | /api/v1/projects/:projectID/tasks          | sim  |
| GET    | /api/v1/tasks/:taskID                      | sim  |
| PATCH  | /api/v1/tasks/:taskID                      | sim  |
| DELETE | /api/v1/tasks/:taskID                      | sim  |
| GET    | /api/v1/tasks/:taskID/comments             | sim  |
| POST   | /api/v1/tasks/:taskID/comments             | sim  |
| DELETE | /api/v1/comments/:id                       | sim  |
| GET    | /healthz                                   | -    |
| GET    | /readyz                                    | -    |

Auth: `Authorization: Bearer <token>` (token vem de `/auth/login`).

## Testes

```bash
make test               # unit tests
make test-integration   # integração com testcontainers (precisa Docker)
```

## Makefile

| Target            | Descrição                          |
|-------------------|------------------------------------|
| run               | `go run ./cmd/api`                 |
| test              | unit tests                         |
| test-integration  | integração com testcontainers      |
| build             | binário em `bin/api`               |
| lint              | golangci-lint                      |
| migrate-up        | aplicar migrations                 |
| migrate-down      | reverter última migration          |
| migrate-create    | criar nova migration (`NAME=foo`)  |
| docker-up         | sobe stack completa                |
| docker-down       | para stack                         |
