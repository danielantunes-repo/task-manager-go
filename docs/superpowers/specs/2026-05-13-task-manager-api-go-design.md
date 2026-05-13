# Task Manager API em Go — Design

**Data:** 2026-05-13
**Status:** Aprovado (brainstorming)
**Tipo:** Projeto de estudo, production-ready

## Visão geral

API REST em Go para gerenciamento de tarefas (Users, Projects, Tasks, Comments). O objetivo é exercitar Go production-ready com stack popular (Gin + GORM), cobrindo auth, persistência, validação, testes, observabilidade e deploy via Docker.

**Stack escolhida:**
- Linguagem: Go 1.23+
- HTTP framework: Gin (`github.com/gin-gonic/gin`)
- ORM: GORM (`gorm.io/gorm` + `gorm.io/driver/postgres`)
- Banco: PostgreSQL 16
- Auth: JWT HS256 (`github.com/golang-jwt/jwt/v5`)
- Validação: `github.com/go-playground/validator/v10` (via Gin binding)
- Migrations: `github.com/golang-migrate/migrate/v4`
- Logging: `log/slog` (stdlib)
- Testes: stdlib + `github.com/testcontainers/testcontainers-go`
- UUID: `github.com/google/uuid`
- Config: `github.com/joho/godotenv`
- Deploy: Docker multi-stage + docker-compose

**Não escopo (YAGNI):**
- Refresh tokens (login refaz quando expira)
- Roles/permissions além de owner-based
- Real-time/WebSocket
- Upload de arquivos
- Email/notificações
- Rate limiting (deixar pra evolução)
- Documentação OpenAPI/Swagger (deixar pra evolução)

## Arquitetura

### Layout (flat por feature)

```
.
├── cmd/api/
│   └── main.go              # entrypoint
├── internal/
│   ├── config/              # carrega .env, struct Config
│   │   └── config.go
│   ├── database/            # conexão GORM + runner de migrations
│   │   └── postgres.go
│   ├── auth/                # JWT + bcrypt
│   │   ├── jwt.go
│   │   └── password.go
│   ├── middleware/          # cross-cutting
│   │   ├── auth.go          # AuthRequired
│   │   ├── logger.go
│   │   ├── recovery.go
│   │   ├── cors.go
│   │   └── request_id.go
│   ├── httpx/               # helpers HTTP
│   │   ├── response.go      # JSON envelopes
│   │   ├── errors.go        # sentinel errors + WriteError
│   │   └── pagination.go    # parse page/limit
│   ├── user/
│   │   ├── model.go
│   │   ├── dto.go
│   │   ├── repository.go
│   │   ├── service.go
│   │   ├── handler.go
│   │   └── routes.go
│   ├── project/             # mesma estrutura
│   ├── task/                # mesma estrutura
│   └── comment/             # mesma estrutura
├── migrations/              # arquivos .up.sql / .down.sql
├── docker-compose.yml
├── Dockerfile
├── Makefile
├── .env.example
├── .gitignore
├── go.mod
├── go.sum
└── README.md
```

### Princípios

- `internal/` impede import externo (idioma Go); só `cmd/` consome.
- Infra cross-cutting (`auth/`, `middleware/`, `httpx/`, `database/`, `config/`) fica fora das features.
- Cada feature expõe `RegisterRoutes(rg *gin.RouterGroup, deps...)` chamado pelo `main.go`.
- Repository é interface, com implementação GORM. Permite mocks em testes unitários.
- Dependency injection manual no `main.go` (sem framework de DI).

### Camadas por feature

```
handler.go      → recebe gin.Context, parse DTO, chama service, escreve resposta
service.go      → regras de negócio, autorização, retorna sentinel errors
repository.go   → interface + impl GORM (queries, sem regra de negócio)
model.go        → GORM model (tags, hooks BeforeCreate)
dto.go          → structs de request/response com tags binding e json
routes.go       → registra rotas no router group
```

## Modelo de dados

### User
| Campo      | Tipo        | Notas                                |
|------------|-------------|--------------------------------------|
| ID         | uuid (PK)   | gerado em BeforeCreate               |
| Email      | string      | unique, indexed                      |
| Password   | string      | bcrypt cost 12, `json:"-"`           |
| Name       | string      |                                      |
| CreatedAt  | time.Time   |                                      |
| UpdatedAt  | time.Time   |                                      |
| DeletedAt  | gorm.DeletedAt | soft delete                       |

### Project
| Campo       | Tipo        | Notas                          |
|-------------|-------------|--------------------------------|
| ID          | uuid (PK)   |                                |
| OwnerID     | uuid (FK)   | indexed; → User.ID             |
| Name        | string      | required, max 200              |
| Description | string      | max 2000                       |
| CreatedAt   | time.Time   |                                |
| UpdatedAt   | time.Time   |                                |
| DeletedAt   | gorm.DeletedAt |                             |

### Task
| Campo       | Tipo        | Notas                                    |
|-------------|-------------|------------------------------------------|
| ID          | uuid (PK)   |                                          |
| ProjectID   | uuid (FK)   | indexed; → Project.ID                    |
| Title       | string      | required, max 200                        |
| Description | string      | max 5000                                 |
| Status      | enum string | `todo` \| `in_progress` \| `done`        |
| Priority    | enum string | `low` \| `medium` \| `high`              |
| DueDate     | *time.Time  | nullable                                 |
| AssignedTo  | *uuid (FK)  | nullable; → User.ID                      |
| CreatedAt   | time.Time   |                                          |
| UpdatedAt   | time.Time   |                                          |
| DeletedAt   | gorm.DeletedAt |                                       |

### Comment
| Campo     | Tipo        | Notas                       |
|-----------|-------------|-----------------------------|
| ID        | uuid (PK)   |                             |
| TaskID    | uuid (FK)   | indexed; → Task.ID          |
| AuthorID  | uuid (FK)   | → User.ID                   |
| Body      | string      | required, max 2000          |
| CreatedAt | time.Time   |                             |
| UpdatedAt | time.Time   |                             |
| DeletedAt | gorm.DeletedAt |                          |

### Relações
- 1 User → N Projects (como dono via `OwnerID`)
- 1 Project → N Tasks
- 1 Task → N Comments
- 1 Task pode ser assigned a 1 User (nullable)

### Autorização (regras de negócio)
- Usuário só vê/edita Projects onde é dono.
- Tasks/Comments herdam permissão via Project (a query sempre faz JOIN ou validação no service).
- Comment só pode ser deletado pelo autor.
- Não há sistema de "share" nesta versão.
- **`AssignedTo` é apenas metadata** — não concede acesso ao assignee. Só o dono do projeto consegue ler/editar tasks. Compartilhamento real (membros de projeto, permissões granulares) fica fora de escopo.

## API HTTP

### Convenções
- Prefixo: `/api/v1`
- Content-Type: `application/json`
- Auth: `Authorization: Bearer <jwt>`
- Paginação: `?page=1&limit=20` (default page=1, limit=20, max limit=100)
- Filtros: query string específicos por endpoint
- IDs: UUIDs em path params

### Formato de resposta

Sucesso (single):
```json
{ "data": { ... } }
```

Sucesso (lista):
```json
{ "data": [...], "meta": { "page": 1, "limit": 20, "total": 42 } }
```

Erro:
```json
{ "error": "not_found", "message": "project not found" }
```

### Endpoints

**Auth (público)**
```
POST   /api/v1/auth/register   201   body: {email, password, name}      → {data: {user, token}}
POST   /api/v1/auth/login      200   body: {email, password}            → {data: {user, token}}
```

**User (autenticado)**
```
GET    /api/v1/users/me        200                                      → {data: user}
PATCH  /api/v1/users/me        200   body: {name?, email?}              → {data: user}
```

**Projects (autenticado, scoped ao owner)**
```
GET    /api/v1/projects                       200   ?page&limit          → {data: [], meta}
POST   /api/v1/projects                       201   body: {name, description}
GET    /api/v1/projects/:id                   200                        → 403 se não é dono
PATCH  /api/v1/projects/:id                   200   body: {name?, description?}
DELETE /api/v1/projects/:id                   204                        → soft delete
```

**Tasks (autenticado, scoped via project)**
```
GET    /api/v1/projects/:projectID/tasks      200   ?status&priority&assigned_to&page&limit
POST   /api/v1/projects/:projectID/tasks      201   body: {title, description?, status?, priority?, due_date?, assigned_to?}
GET    /api/v1/tasks/:id                      200
PATCH  /api/v1/tasks/:id                      200   body: campos parciais
DELETE /api/v1/tasks/:id                      204
```

**Comments (autenticado, scoped via task)**
```
GET    /api/v1/tasks/:taskID/comments         200   ?page&limit
POST   /api/v1/tasks/:taskID/comments         201   body: {body}
DELETE /api/v1/comments/:id                   204                        → 403 se não é autor
```

**Health**
```
GET    /healthz                200   → {status: "ok"}
GET    /readyz                 200   → {status: "ok"}, 503 se DB unreachable
```

### Códigos de status
- `200` OK (GET, PATCH com retorno)
- `201` Created (POST)
- `204` No Content (DELETE)
- `400` Bad Request (validação)
- `401` Unauthorized (auth ausente/inválida)
- `403` Forbidden (sem permissão sobre o recurso)
- `404` Not Found
- `409` Conflict (ex: email duplicado)
- `500` Internal Server Error

## Autenticação & autorização

### JWT
- Algoritmo: HS256
- Secret: env `JWT_SECRET` (mínimo 32 bytes)
- Claims: `sub` (user ID), `email`, `iat`, `exp`
- TTL: 1h (configurável via `JWT_TTL`)
- Header: `Authorization: Bearer <token>`
- Refresh: fora de escopo

### Senhas
- Hash: `golang.org/x/crypto/bcrypt`, cost 12
- Validação mínima: 8 caracteres (sem regras complexas nesta versão)
- Campo `Password` no model tem tag `json:"-"` para nunca ser serializado

### Middleware chain
```
1. RequestID       → gera UUID, injeta em context, header X-Request-ID
2. Logger          → log estruturado (slog) por request
3. Recovery        → captura panics, retorna 500, loga stack
4. CORS            → origins configuráveis via env
5. AuthRequired    → aplicado em route groups protegidos
                     - extrai Bearer
                     - valida assinatura/expiração
                     - injeta userID no gin.Context
```

### Autorização (não é middleware)
Cada service que toca recursos com dono valida `resource.OwnerID == ctxUserID` e retorna `ErrForbidden` se não bater. Helper `httpx.AssertOwner(ownerID, ctxUserID) error` centraliza a checagem. Tasks e Comments validam ownership via Project carregado.

## Validação & tratamento de erros

### Validação de entrada
- `go-playground/validator/v10` via `c.ShouldBindJSON(&dto)` do Gin
- Tags nos DTOs: `binding:"required,email,min=3,max=200"`, etc.
- Erro de bind/validation vira `400 Bad Request` com mensagem do validator

### Validação de negócio
- Fica no **service**, não no handler
- Ex: email duplicado → `ErrConflict`
- Ex: project pertence a outro user → `ErrForbidden`

### Sentinel errors

Definidos em `internal/httpx/errors.go`:
```go
var (
    ErrNotFound      = errors.New("resource not found")
    ErrForbidden     = errors.New("forbidden")
    ErrConflict      = errors.New("conflict")
    ErrInvalidInput  = errors.New("invalid input")
    ErrUnauthorized  = errors.New("unauthorized")
)
```

Services envolvem com contexto: `fmt.Errorf("%w: email already registered", ErrConflict)`.

### Error mapping centralizado

`httpx.WriteError(c, err)`:
- `errors.Is(err, ErrNotFound)`      → 404
- `errors.Is(err, ErrForbidden)`     → 403
- `errors.Is(err, ErrConflict)`      → 409
- `errors.Is(err, ErrUnauthorized)`  → 401
- `errors.Is(err, ErrInvalidInput)`  → 400
- default                            → 500 (não vaza `err.Error()`, loga stack)

Handler vira: `if err != nil { httpx.WriteError(c, err); return }`.

## Logging

- Lib: `log/slog` (stdlib)
- Handler JSON em produção, text em dev (controlado por `APP_ENV`)
- Logger injetado via construtor em services/repos (sem singleton global)
- Middleware Logger registra toda request:
  ```json
  {"time":"...","level":"INFO","msg":"http_request","request_id":"...","method":"GET","path":"/api/v1/projects","status":200,"latency_ms":12,"user_id":"..."}
  ```
- Erros 5xx logam com stack trace; 4xx logam em INFO/WARN
- **Sem PII em logs:** nunca logar email/senha; user_id é OK

## Testes

### Unitários
- Alvo: `service`, `middleware`, `auth`, `httpx`
- Repository mockado por struct manual implementando a interface (Go idiomático, sem framework)
- Localização: arquivos `*_test.go` ao lado do código

### Integração
- Lib: `github.com/testcontainers/testcontainers-go` com módulo `postgres`
- Setup once per package: spinna Postgres, roda migrations, retorna `*gorm.DB`
- Testa fluxos HTTP end-to-end com `httptest.NewServer` + cliente HTTP real
- Cobre: caminhos felizes + 1-2 erros por endpoint (auth fail, not found, forbidden)
- Build tag: `//go:build integration` → executados via `make test-integration`

### Sem mock de DB
Testes que tocam repositório usam Postgres real via testcontainers — política explícita para evitar divergência mock/prod em queries.

## Migrations

- Lib: `github.com/golang-migrate/migrate/v4` com driver postgres
- Arquivos SQL em `migrations/`:
  - `0001_create_users.up.sql` / `.down.sql`
  - `0002_create_projects.up.sql` / `.down.sql`
  - `0003_create_tasks.up.sql` / `.down.sql`
  - `0004_create_comments.up.sql` / `.down.sql`
- Executadas via CLI (Makefile), **não** automaticamente no boot
- GORM `AutoMigrate` desligado em prod

## Configuração (env vars)

```
APP_ENV=development              # development | production
PORT=8080
DATABASE_URL=postgres://user:pass@localhost:5432/taskmanager?sslmode=disable
JWT_SECRET=<32+ bytes random>
JWT_TTL=1h
CORS_ORIGINS=http://localhost:3000
LOG_LEVEL=info                   # debug | info | warn | error
```

- Carregado por `godotenv` em dev (.env)
- Em prod, env vars do sistema (sem .env)
- Struct `Config` parseada uma vez no `main.go`, injetada nas features

## Deploy & tooling

### Dockerfile (multi-stage)
- Stage 1: `golang:1.23-alpine` → `go mod download`, `CGO_ENABLED=0 go build` → binário estático
- Stage 2: `gcr.io/distroless/static-debian12` → COPY binário, USER nonroot, EXPOSE 8080

### docker-compose.yml
- Service `postgres`: `postgres:16-alpine`, volume nomeado, healthcheck via `pg_isready`
- Service `api`: build `.`, `depends_on: postgres healthy`, `env_file: .env`

### Makefile
```
make run               # go run ./cmd/api
make test              # go test ./... -race -cover
make test-integration  # go test ./... -tags=integration
make migrate-up        # migrate -path migrations -database $DB_URL up
make migrate-down      # migrate -path migrations -database $DB_URL down 1
make migrate-create    # migrate create -ext sql -dir migrations -seq $NAME
make lint              # golangci-lint run
make build             # go build -o bin/api ./cmd/api
make docker-up         # docker compose up --build
make docker-down       # docker compose down
```

### Linter
- `golangci-lint` com config padrão + `errcheck`, `gosec`, `revive`, `gocyclo`

## Graceful shutdown

`main.go`:
1. Escuta `SIGINT` / `SIGTERM` via `signal.NotifyContext`
2. Quando sinal chega, chama `server.Shutdown(ctx)` com timeout 30s
3. Fecha conexão DB (`sqlDB.Close()`)
4. Loga "shutdown complete" e sai

Exercita context propagation idiomático em Go.

## Sequência de implementação (visão geral)

1. **Bootstrap:** `go mod init`, layout de pastas, .gitignore, README inicial
2. **Config + DB:** `config/`, `database/`, `cmd/api/main.go` com conexão e healthz
3. **Migrations:** users → projects → tasks → comments
4. **Auth + User:** `auth/` (JWT + bcrypt), feature `user/` com register/login/me
5. **Middleware:** RequestID, Logger, Recovery, CORS, AuthRequired
6. **Httpx:** sentinel errors, WriteError, response envelopes, pagination
7. **Projects:** CRUD completo com ownership
8. **Tasks:** CRUD com filtros, scoped via project
9. **Comments:** CRUD scoped via task
10. **Testes integração:** smoke test por feature
11. **Tooling:** Makefile, Dockerfile, docker-compose, .env.example
12. **Polish:** graceful shutdown, README com docs de uso

Detalhamento de cada etapa fica no plano de implementação (próximo passo).
