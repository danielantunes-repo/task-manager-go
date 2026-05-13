# Task Manager API em Go — Plano de Implementação

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Construir uma API REST production-ready em Go para gerenciamento de tarefas (Users, Projects, Tasks, Comments) com auth JWT, persistência Postgres, validação, testes e deploy via Docker.

**Architecture:** Layout flat por feature em `internal/`, com handler/service/repository por entidade. Infra cross-cutting (config, auth, middleware, httpx) fora das features. Repository é interface mockável; testes de integração usam Postgres real via testcontainers.

**Tech Stack:** Go 1.23+, Gin, GORM, PostgreSQL 16, JWT (HS256), golang-migrate, slog, testcontainers-go, Docker multi-stage.

**Spec:** `docs/superpowers/specs/2026-05-13-task-manager-api-go-design.md`

---

## File structure

```
.
├── cmd/api/main.go
├── internal/
│   ├── config/config.go
│   ├── database/postgres.go
│   ├── auth/{jwt.go, password.go}
│   ├── middleware/{auth.go, logger.go, recovery.go, cors.go, request_id.go}
│   ├── httpx/{response.go, errors.go, pagination.go}
│   ├── user/{model.go, dto.go, repository.go, service.go, handler.go, routes.go}
│   ├── project/{...mesma estrutura...}
│   ├── task/{...mesma estrutura...}
│   └── comment/{...mesma estrutura...}
├── migrations/
│   ├── 0001_create_users.up.sql / .down.sql
│   ├── 0002_create_projects.up.sql / .down.sql
│   ├── 0003_create_tasks.up.sql / .down.sql
│   └── 0004_create_comments.up.sql / .down.sql
├── Dockerfile
├── docker-compose.yml
├── Makefile
├── .env.example
├── .gitignore
├── go.mod
└── README.md
```

**Convenções globais:**
- Cada arquivo tem uma responsabilidade clara.
- Repositórios são **interfaces** (definidas no service ou ao lado), com implementação GORM.
- Services recebem dependências via construtor (injeção manual).
- Testes unitários ao lado do código (`*_test.go`). Testes de integração usam build tag `//go:build integration`.
- Após cada task: `go test ./...` deve passar. Commit por task.

---

## Phase 1 — Foundation

### Task 1: Bootstrap do projeto

**Files:**
- Create: `go.mod`
- Create: `.gitignore`
- Create: `.env.example`
- Create: `README.md`

- [ ] **Step 1: Inicializar módulo Go**

Run:
```bash
go mod init github.com/dapjw/taskmanager
```
Expected: arquivo `go.mod` criado com `module github.com/dapjw/taskmanager` e `go 1.23`.

- [ ] **Step 2: Criar `.gitignore`**

Conteúdo de `.gitignore`:
```
# Binaries
bin/
*.exe

# Env / secrets
.env
.env.local

# Coverage
*.out
coverage.html

# IDE
.idea/
.vscode/
*.swp

# OS
.DS_Store
Thumbs.db
```

- [ ] **Step 3: Criar `.env.example`**

Conteúdo de `.env.example`:
```
APP_ENV=development
PORT=8080
DATABASE_URL=postgres://taskmanager:taskmanager@localhost:5432/taskmanager?sslmode=disable
JWT_SECRET=change-me-please-use-a-32-byte-random-string
JWT_TTL=1h
CORS_ORIGINS=http://localhost:3000
LOG_LEVEL=info
```

- [ ] **Step 4: Criar `README.md` mínimo**

Conteúdo de `README.md`:
```markdown
# Task Manager API

REST API em Go para gerenciamento de tarefas. Stack: Gin + GORM + Postgres + JWT.

## Quickstart

\`\`\`bash
cp .env.example .env
docker compose up -d postgres
make migrate-up
make run
\`\`\`

Veja `docs/superpowers/specs/` e `docs/superpowers/plans/` para detalhes.
```

- [ ] **Step 5: Commit**

```bash
git add go.mod .gitignore .env.example README.md
git commit -m "chore: project bootstrap"
```

---

### Task 2: Config loader

**Files:**
- Create: `internal/config/config.go`
- Create: `internal/config/config_test.go`

- [ ] **Step 1: Escrever teste de carregamento de config**

Conteúdo de `internal/config/config_test.go`:
```go
package config

import (
	"testing"
	"time"
)

func TestLoad_FromEnv(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("PORT", "9090")
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("JWT_SECRET", "this-is-a-32-byte-secret-key-1234")
	t.Setenv("JWT_TTL", "2h")
	t.Setenv("CORS_ORIGINS", "http://a,http://b")
	t.Setenv("LOG_LEVEL", "debug")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if cfg.AppEnv != "production" {
		t.Errorf("AppEnv = %q", cfg.AppEnv)
	}
	if cfg.Port != "9090" {
		t.Errorf("Port = %q", cfg.Port)
	}
	if cfg.JWTTTL != 2*time.Hour {
		t.Errorf("JWTTTL = %v", cfg.JWTTTL)
	}
	if len(cfg.CORSOrigins) != 2 || cfg.CORSOrigins[0] != "http://a" {
		t.Errorf("CORSOrigins = %v", cfg.CORSOrigins)
	}
}

func TestLoad_RejectsShortSecret(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("JWT_SECRET", "short")
	_, err := Load()
	if err == nil {
		t.Fatal("expected error for short JWT_SECRET")
	}
}

func TestLoad_RequiresDatabaseURL(t *testing.T) {
	t.Setenv("JWT_SECRET", "this-is-a-32-byte-secret-key-1234")
	t.Setenv("DATABASE_URL", "")
	_, err := Load()
	if err == nil {
		t.Fatal("expected error for missing DATABASE_URL")
	}
}
```

- [ ] **Step 2: Rodar teste — deve falhar (sem implementação)**

Run: `go test ./internal/config/...`
Expected: erro de compilação (`undefined: Load`).

- [ ] **Step 3: Implementar `Load()`**

Conteúdo de `internal/config/config.go`:
```go
package config

import (
	"errors"
	"os"
	"strings"
	"time"
)

type Config struct {
	AppEnv       string
	Port         string
	DatabaseURL  string
	JWTSecret    string
	JWTTTL       time.Duration
	CORSOrigins  []string
	LogLevel     string
}

func Load() (*Config, error) {
	cfg := &Config{
		AppEnv:      getOr("APP_ENV", "development"),
		Port:        getOr("PORT", "8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		JWTSecret:   os.Getenv("JWT_SECRET"),
		LogLevel:    getOr("LOG_LEVEL", "info"),
	}

	if cfg.DatabaseURL == "" {
		return nil, errors.New("DATABASE_URL is required")
	}
	if len(cfg.JWTSecret) < 32 {
		return nil, errors.New("JWT_SECRET must be at least 32 bytes")
	}

	ttlStr := getOr("JWT_TTL", "1h")
	ttl, err := time.ParseDuration(ttlStr)
	if err != nil {
		return nil, err
	}
	cfg.JWTTTL = ttl

	origins := getOr("CORS_ORIGINS", "")
	if origins != "" {
		cfg.CORSOrigins = strings.Split(origins, ",")
	}

	return cfg, nil
}

func getOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
```

- [ ] **Step 4: Rodar testes — devem passar**

Run: `go test ./internal/config/... -v`
Expected: PASS para os 3 testes.

- [ ] **Step 5: Commit**

```bash
git add internal/config/
git commit -m "feat(config): load and validate environment configuration"
```

---

### Task 3: Conexão Postgres

**Files:**
- Create: `internal/database/postgres.go`

- [ ] **Step 1: Adicionar deps GORM + Postgres driver**

Run:
```bash
go get gorm.io/gorm gorm.io/driver/postgres
```

- [ ] **Step 2: Implementar `Connect()`**

Conteúdo de `internal/database/postgres.go`:
```go
package database

import (
	"fmt"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Connect(dsn string, appEnv string) (*gorm.DB, error) {
	logLevel := logger.Silent
	if appEnv == "development" {
		logLevel = logger.Warn
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger:      logger.Default.LogMode(logLevel),
		PrepareStmt: true,
	})
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get sql.DB: %w", err)
	}
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)

	return db, nil
}

func Close(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
```

Não há teste unitário (conexão real fica nos testes de integração das features).

- [ ] **Step 3: Verificar compilação**

Run: `go build ./...`
Expected: build OK, sem erros.

- [ ] **Step 4: Commit**

```bash
git add internal/database/ go.mod go.sum
git commit -m "feat(database): postgres connection via gorm"
```

---

### Task 4: docker-compose com Postgres + Makefile inicial

**Files:**
- Create: `docker-compose.yml`
- Create: `Makefile`

- [ ] **Step 1: Criar `docker-compose.yml`**

Conteúdo:
```yaml
services:
  postgres:
    image: postgres:16-alpine
    environment:
      POSTGRES_USER: taskmanager
      POSTGRES_PASSWORD: taskmanager
      POSTGRES_DB: taskmanager
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U taskmanager"]
      interval: 5s
      timeout: 5s
      retries: 10

volumes:
  postgres_data:
```

- [ ] **Step 2: Criar `Makefile` inicial**

Conteúdo:
```makefile
.PHONY: run test test-integration build lint docker-up docker-down

run:
	go run ./cmd/api

test:
	go test ./... -race -cover

test-integration:
	go test ./... -tags=integration -race -count=1

build:
	go build -o bin/api ./cmd/api

lint:
	golangci-lint run

docker-up:
	docker compose up -d

docker-down:
	docker compose down
```

- [ ] **Step 3: Subir Postgres e verificar**

Run:
```bash
docker compose up -d postgres
docker compose ps
```
Expected: serviço `postgres` em estado `healthy`.

- [ ] **Step 4: Commit**

```bash
git add docker-compose.yml Makefile
git commit -m "chore: docker-compose with postgres and initial makefile"
```

---

### Task 5: Main + endpoint /healthz e /readyz

**Files:**
- Create: `cmd/api/main.go`

- [ ] **Step 1: Adicionar deps Gin + godotenv**

Run:
```bash
go get github.com/gin-gonic/gin github.com/joho/godotenv
```

- [ ] **Step 2: Implementar `main.go` mínimo**

Conteúdo de `cmd/api/main.go`:
```go
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"github.com/dapjw/taskmanager/internal/config"
	"github.com/dapjw/taskmanager/internal/database"
)

func main() {
	_ = godotenv.Load()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	cfg, err := config.Load()
	if err != nil {
		logger.Error("config load failed", "err", err)
		os.Exit(1)
	}

	db, err := database.Connect(cfg.DatabaseURL, cfg.AppEnv)
	if err != nil {
		logger.Error("db connect failed", "err", err)
		os.Exit(1)
	}
	defer func() { _ = database.Close(db) }()

	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	r.GET("/readyz", func(c *gin.Context) {
		sqlDB, err := db.DB()
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "db_error"})
			return
		}
		if err := sqlDB.Ping(); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "db_unreachable"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		logger.Info("server starting", "port", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server failed", "err", err)
			os.Exit(1)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()

	logger.Info("shutdown requested")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("shutdown error", "err", err)
	}
	logger.Info("shutdown complete")
}
```

- [ ] **Step 3: Criar `.env` local e rodar**

Run:
```bash
cp .env.example .env
docker compose up -d postgres
go run ./cmd/api
```
Em outro terminal:
```bash
curl http://localhost:8080/healthz
curl http://localhost:8080/readyz
```
Expected: `{"status":"ok"}` em ambos. Logs em JSON no terminal do servidor. Ctrl+C deve mostrar "shutdown complete".

- [ ] **Step 4: Commit**

```bash
git add cmd/api/main.go go.mod go.sum
git commit -m "feat(api): main with healthz, readyz and graceful shutdown"
```

---

### Task 6: Migrations — setup + users

**Files:**
- Create: `migrations/0001_create_users.up.sql`
- Create: `migrations/0001_create_users.down.sql`
- Modify: `Makefile`

- [ ] **Step 1: Instalar golang-migrate CLI**

Run (Windows):
```bash
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
migrate -version
```
Expected: versão impressa.

- [ ] **Step 2: Criar migration `0001_create_users.up.sql`**

Conteúdo:
```sql
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE users (
    id          UUID PRIMARY KEY,
    email       TEXT NOT NULL UNIQUE,
    password    TEXT NOT NULL,
    name        TEXT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at  TIMESTAMPTZ
);

CREATE INDEX idx_users_deleted_at ON users(deleted_at);
```

- [ ] **Step 3: Criar `0001_create_users.down.sql`**

Conteúdo:
```sql
DROP TABLE IF EXISTS users;
```

- [ ] **Step 4: Adicionar targets de migration no `Makefile`**

Adicionar ao final do `Makefile`:
```makefile
DB_URL ?= postgres://taskmanager:taskmanager@localhost:5432/taskmanager?sslmode=disable

migrate-up:
	migrate -path migrations -database "$(DB_URL)" up

migrate-down:
	migrate -path migrations -database "$(DB_URL)" down 1

migrate-create:
	migrate create -ext sql -dir migrations -seq $(NAME)
```

- [ ] **Step 5: Rodar migration e verificar**

Run:
```bash
make migrate-up
docker compose exec postgres psql -U taskmanager -d taskmanager -c "\d users"
```
Expected: tabela `users` listada com as colunas esperadas.

- [ ] **Step 6: Commit**

```bash
git add migrations/ Makefile
git commit -m "feat(migrations): create users table"
```

---

## Phase 2 — Cross-cutting infra

### Task 7: httpx — response helpers e error mapping

**Files:**
- Create: `internal/httpx/errors.go`
- Create: `internal/httpx/errors_test.go`
- Create: `internal/httpx/response.go`
- Create: `internal/httpx/pagination.go`
- Create: `internal/httpx/pagination_test.go`

- [ ] **Step 1: Escrever teste para `WriteError`**

Conteúdo de `internal/httpx/errors_test.go`:
```go
package httpx

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestWriteError_MapsSentinels(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cases := []struct {
		name    string
		err     error
		want    int
	}{
		{"not_found", ErrNotFound, http.StatusNotFound},
		{"forbidden", ErrForbidden, http.StatusForbidden},
		{"conflict", ErrConflict, http.StatusConflict},
		{"unauthorized", ErrUnauthorized, http.StatusUnauthorized},
		{"invalid_input", ErrInvalidInput, http.StatusBadRequest},
		{"wrapped", fmt.Errorf("%w: details", ErrConflict), http.StatusConflict},
		{"unknown", errors.New("boom"), http.StatusInternalServerError},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			WriteError(c, tc.err)
			if w.Code != tc.want {
				t.Errorf("status = %d, want %d", w.Code, tc.want)
			}
		})
	}
}
```

- [ ] **Step 2: Rodar teste — falha**

Run: `go test ./internal/httpx/...`
Expected: erro de compilação.

- [ ] **Step 3: Implementar `errors.go`**

Conteúdo de `internal/httpx/errors.go`:
```go
package httpx

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

var (
	ErrNotFound     = errors.New("resource not found")
	ErrForbidden    = errors.New("forbidden")
	ErrConflict     = errors.New("conflict")
	ErrInvalidInput = errors.New("invalid input")
	ErrUnauthorized = errors.New("unauthorized")
)

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

func WriteError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "not_found", Message: err.Error()})
	case errors.Is(err, ErrForbidden):
		c.JSON(http.StatusForbidden, ErrorResponse{Error: "forbidden", Message: err.Error()})
	case errors.Is(err, ErrConflict):
		c.JSON(http.StatusConflict, ErrorResponse{Error: "conflict", Message: err.Error()})
	case errors.Is(err, ErrUnauthorized):
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "unauthorized", Message: err.Error()})
	case errors.Is(err, ErrInvalidInput):
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid_input", Message: err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "internal_error", Message: "internal server error"})
	}
}
```

- [ ] **Step 4: Implementar `response.go`**

Conteúdo de `internal/httpx/response.go`:
```go
package httpx

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Meta struct {
	Page  int   `json:"page"`
	Limit int   `json:"limit"`
	Total int64 `json:"total"`
}

func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, gin.H{"data": data})
}

func Created(c *gin.Context, data any) {
	c.JSON(http.StatusCreated, gin.H{"data": data})
}

func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

func List(c *gin.Context, data any, meta Meta) {
	c.JSON(http.StatusOK, gin.H{"data": data, "meta": meta})
}
```

- [ ] **Step 5: Escrever teste de `pagination.go`**

Conteúdo de `internal/httpx/pagination_test.go`:
```go
package httpx

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestParsePagination_Defaults(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/", nil)
	p := ParsePagination(c)
	if p.Page != 1 || p.Limit != 20 {
		t.Errorf("got %+v, want page=1 limit=20", p)
	}
}

func TestParsePagination_CapsLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/?page=3&limit=500", nil)
	p := ParsePagination(c)
	if p.Page != 3 || p.Limit != 100 {
		t.Errorf("got %+v, want page=3 limit=100", p)
	}
}

func TestParsePagination_Offset(t *testing.T) {
	p := Pagination{Page: 3, Limit: 20}
	if p.Offset() != 40 {
		t.Errorf("Offset() = %d, want 40", p.Offset())
	}
}
```

- [ ] **Step 6: Implementar `pagination.go`**

Conteúdo de `internal/httpx/pagination.go`:
```go
package httpx

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

type Pagination struct {
	Page  int
	Limit int
}

func (p Pagination) Offset() int {
	return (p.Page - 1) * p.Limit
}

func ParsePagination(c *gin.Context) Pagination {
	page, _ := strconv.Atoi(c.Query("page"))
	limit, _ := strconv.Atoi(c.Query("limit"))
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	return Pagination{Page: page, Limit: limit}
}
```

- [ ] **Step 7: Rodar testes — devem passar**

Run: `go test ./internal/httpx/... -v`
Expected: PASS para todos.

- [ ] **Step 8: Commit**

```bash
git add internal/httpx/
git commit -m "feat(httpx): response helpers, error mapping, pagination"
```

---

### Task 8: Auth — password hashing

**Files:**
- Create: `internal/auth/password.go`
- Create: `internal/auth/password_test.go`

- [ ] **Step 1: Adicionar dep bcrypt**

Run:
```bash
go get golang.org/x/crypto/bcrypt
```

- [ ] **Step 2: Escrever teste**

Conteúdo de `internal/auth/password_test.go`:
```go
package auth

import "testing"

func TestHashPassword_AndCompare(t *testing.T) {
	plain := "s3cretP@ss"
	hash, err := HashPassword(plain)
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if hash == plain {
		t.Fatal("hash equals plain")
	}
	if err := ComparePassword(hash, plain); err != nil {
		t.Errorf("ComparePassword: %v", err)
	}
	if err := ComparePassword(hash, "wrong"); err == nil {
		t.Error("expected mismatch error")
	}
}

func TestHashPassword_RejectsEmpty(t *testing.T) {
	if _, err := HashPassword(""); err == nil {
		t.Error("expected error for empty password")
	}
}
```

- [ ] **Step 3: Rodar teste — falha**

Run: `go test ./internal/auth/...`
Expected: erro de compilação.

- [ ] **Step 4: Implementar**

Conteúdo de `internal/auth/password.go`:
```go
package auth

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
)

const bcryptCost = 12

func HashPassword(plain string) (string, error) {
	if plain == "" {
		return "", errors.New("password cannot be empty")
	}
	b, err := bcrypt.GenerateFromPassword([]byte(plain), bcryptCost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func ComparePassword(hash, plain string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain))
}
```

- [ ] **Step 5: Rodar — passa**

Run: `go test ./internal/auth/... -v`
Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add internal/auth/password.go internal/auth/password_test.go go.mod go.sum
git commit -m "feat(auth): bcrypt password hashing"
```

---

### Task 9: Auth — JWT

**Files:**
- Create: `internal/auth/jwt.go`
- Create: `internal/auth/jwt_test.go`

- [ ] **Step 1: Adicionar deps jwt + uuid**

Run:
```bash
go get github.com/golang-jwt/jwt/v5 github.com/google/uuid
```

- [ ] **Step 2: Escrever teste**

Conteúdo de `internal/auth/jwt_test.go`:
```go
package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestJWT_GenerateAndParse(t *testing.T) {
	secret := "this-is-a-32-byte-secret-key-1234"
	tm := NewJWTManager(secret, time.Hour)

	userID := uuid.New()
	tok, err := tm.Generate(userID, "alice@example.com")
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	claims, err := tm.Parse(tok)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if claims.UserID != userID {
		t.Errorf("UserID = %v, want %v", claims.UserID, userID)
	}
	if claims.Email != "alice@example.com" {
		t.Errorf("Email = %q", claims.Email)
	}
}

func TestJWT_RejectsTamperedToken(t *testing.T) {
	tm := NewJWTManager("this-is-a-32-byte-secret-key-1234", time.Hour)
	tok, _ := tm.Generate(uuid.New(), "x@y.com")
	tampered := tok + "x"
	if _, err := tm.Parse(tampered); err == nil {
		t.Error("expected error parsing tampered token")
	}
}

func TestJWT_RejectsExpiredToken(t *testing.T) {
	tm := NewJWTManager("this-is-a-32-byte-secret-key-1234", -1*time.Minute)
	tok, _ := tm.Generate(uuid.New(), "x@y.com")
	if _, err := tm.Parse(tok); err == nil {
		t.Error("expected error for expired token")
	}
}
```

- [ ] **Step 3: Rodar — falha**

Run: `go test ./internal/auth/...`
Expected: erro de compilação.

- [ ] **Step 4: Implementar**

Conteúdo de `internal/auth/jwt.go`:
```go
package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type Claims struct {
	UserID uuid.UUID `json:"sub"`
	Email  string    `json:"email"`
	jwt.RegisteredClaims
}

type JWTManager struct {
	secret []byte
	ttl    time.Duration
}

func NewJWTManager(secret string, ttl time.Duration) *JWTManager {
	return &JWTManager{secret: []byte(secret), ttl: ttl}
}

func (m *JWTManager) Generate(userID uuid.UUID, email string) (string, error) {
	now := time.Now()
	claims := Claims{
		UserID: userID,
		Email:  email,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(m.ttl)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(m.secret)
}

func (m *JWTManager) Parse(tokenStr string) (*Claims, error) {
	claims := &Claims{}
	tok, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return m.secret, nil
	})
	if err != nil {
		return nil, err
	}
	if !tok.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}
```

- [ ] **Step 5: Rodar — passa**

Run: `go test ./internal/auth/... -v`
Expected: PASS para todos.

- [ ] **Step 6: Commit**

```bash
git add internal/auth/jwt.go internal/auth/jwt_test.go go.mod go.sum
git commit -m "feat(auth): jwt manager (generate, parse, expiration)"
```

---

### Task 10: Middleware — RequestID

**Files:**
- Create: `internal/middleware/request_id.go`
- Create: `internal/middleware/request_id_test.go`

- [ ] **Step 1: Escrever teste**

Conteúdo de `internal/middleware/request_id_test.go`:
```go
package middleware

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRequestID_AddsHeaderAndContext(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(RequestID())
	var captured string
	r.GET("/", func(c *gin.Context) {
		v, _ := c.Get(RequestIDKey)
		if s, ok := v.(string); ok {
			captured = s
		}
		c.Status(200)
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/", nil)
	r.ServeHTTP(w, req)

	if captured == "" {
		t.Error("request id not set in context")
	}
	if w.Header().Get("X-Request-ID") == "" {
		t.Error("X-Request-ID header missing")
	}
}

func TestRequestID_PreservesIncomingHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(RequestID())
	r.GET("/", func(c *gin.Context) { c.Status(200) })

	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("X-Request-ID", "preset-id")
	r.ServeHTTP(w, req)

	if got := w.Header().Get("X-Request-ID"); got != "preset-id" {
		t.Errorf("X-Request-ID = %q, want preset-id", got)
	}
}
```

- [ ] **Step 2: Rodar — falha**

Run: `go test ./internal/middleware/...`
Expected: erro de compilação.

- [ ] **Step 3: Implementar**

Conteúdo de `internal/middleware/request_id.go`:
```go
package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const RequestIDKey = "request_id"

func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader("X-Request-ID")
		if id == "" {
			id = uuid.NewString()
		}
		c.Set(RequestIDKey, id)
		c.Writer.Header().Set("X-Request-ID", id)
		c.Next()
	}
}
```

- [ ] **Step 4: Rodar — passa**

Run: `go test ./internal/middleware/... -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/middleware/request_id.go internal/middleware/request_id_test.go
git commit -m "feat(middleware): request id"
```

---

### Task 11: Middleware — Recovery

**Files:**
- Create: `internal/middleware/recovery.go`
- Create: `internal/middleware/recovery_test.go`

- [ ] **Step 1: Escrever teste**

Conteúdo de `internal/middleware/recovery_test.go`:
```go
package middleware

import (
	"log/slog"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRecovery_CatchesPanic(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(Recovery(slog.Default()))
	r.GET("/", func(c *gin.Context) { panic("boom") })

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))

	if w.Code != 500 {
		t.Errorf("status = %d, want 500", w.Code)
	}
}
```

- [ ] **Step 2: Rodar — falha**

Run: `go test ./internal/middleware/...`
Expected: erro de compilação.

- [ ] **Step 3: Implementar**

Conteúdo de `internal/middleware/recovery.go`:
```go
package middleware

import (
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
)

func Recovery(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if rec := recover(); rec != nil {
				rid, _ := c.Get(RequestIDKey)
				logger.Error("panic recovered",
					"request_id", rid,
					"panic", rec,
					"stack", string(debug.Stack()),
				)
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"error":   "internal_error",
					"message": "internal server error",
				})
			}
		}()
		c.Next()
	}
}
```

- [ ] **Step 4: Rodar — passa**

Run: `go test ./internal/middleware/... -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/middleware/recovery.go internal/middleware/recovery_test.go
git commit -m "feat(middleware): panic recovery"
```

---

### Task 12: Middleware — Logger estruturado

**Files:**
- Create: `internal/middleware/logger.go`
- Create: `internal/middleware/logger_test.go`

- [ ] **Step 1: Escrever teste**

Conteúdo de `internal/middleware/logger_test.go`:
```go
package middleware

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestLogger_LogsRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))

	r := gin.New()
	r.Use(RequestID(), Logger(logger))
	r.GET("/ping", func(c *gin.Context) { c.String(200, "pong") })

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/ping", nil))

	line := strings.TrimSpace(buf.String())
	var m map[string]any
	if err := json.Unmarshal([]byte(line), &m); err != nil {
		t.Fatalf("log not json: %v\n%s", err, line)
	}
	if m["msg"] != "http_request" {
		t.Errorf("msg = %v", m["msg"])
	}
	if m["status"] != float64(200) {
		t.Errorf("status = %v", m["status"])
	}
	if m["path"] != "/ping" {
		t.Errorf("path = %v", m["path"])
	}
}
```

- [ ] **Step 2: Rodar — falha**

Run: `go test ./internal/middleware/...`
Expected: erro de compilação.

- [ ] **Step 3: Implementar**

Conteúdo de `internal/middleware/logger.go`:
```go
package middleware

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

func Logger(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		latency := time.Since(start)

		rid, _ := c.Get(RequestIDKey)
		level := slog.LevelInfo
		if c.Writer.Status() >= 500 {
			level = slog.LevelError
		} else if c.Writer.Status() >= 400 {
			level = slog.LevelWarn
		}

		logger.LogAttrs(c.Request.Context(), level, "http_request",
			slog.Any("request_id", rid),
			slog.String("method", c.Request.Method),
			slog.String("path", c.Request.URL.Path),
			slog.Int("status", c.Writer.Status()),
			slog.Int64("latency_ms", latency.Milliseconds()),
		)
	}
}
```

- [ ] **Step 4: Rodar — passa**

Run: `go test ./internal/middleware/... -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/middleware/logger.go internal/middleware/logger_test.go
git commit -m "feat(middleware): structured request logger"
```

---

### Task 13: Middleware — CORS

**Files:**
- Create: `internal/middleware/cors.go`

- [ ] **Step 1: Implementar**

Conteúdo de `internal/middleware/cors.go`:
```go
package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func CORS(origins []string) gin.HandlerFunc {
	allowed := make(map[string]struct{}, len(origins))
	for _, o := range origins {
		allowed[strings.TrimSpace(o)] = struct{}{}
	}

	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if _, ok := allowed[origin]; ok {
			c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
			c.Writer.Header().Set("Vary", "Origin")
			c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
			c.Writer.Header().Set("Access-Control-Allow-Methods", "GET,POST,PATCH,DELETE,OPTIONS")
			c.Writer.Header().Set("Access-Control-Allow-Headers", "Authorization,Content-Type,X-Request-ID")
		}
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
```

- [ ] **Step 2: Verificar compilação**

Run: `go build ./...`
Expected: build OK.

- [ ] **Step 3: Commit**

```bash
git add internal/middleware/cors.go
git commit -m "feat(middleware): cors with allowlist"
```

---

### Task 14: Middleware — AuthRequired

**Files:**
- Create: `internal/middleware/auth.go`
- Create: `internal/middleware/auth_test.go`

- [ ] **Step 1: Escrever teste**

Conteúdo de `internal/middleware/auth_test.go`:
```go
package middleware

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/dapjw/taskmanager/internal/auth"
)

func TestAuthRequired_RejectsMissingHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)
	jm := auth.NewJWTManager("this-is-a-32-byte-secret-key-1234", time.Hour)
	r := gin.New()
	r.Use(AuthRequired(jm))
	r.GET("/", func(c *gin.Context) { c.Status(200) })

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if w.Code != 401 {
		t.Errorf("status = %d, want 401", w.Code)
	}
}

func TestAuthRequired_RejectsBadToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	jm := auth.NewJWTManager("this-is-a-32-byte-secret-key-1234", time.Hour)
	r := gin.New()
	r.Use(AuthRequired(jm))
	r.GET("/", func(c *gin.Context) { c.Status(200) })

	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Authorization", "Bearer not-a-token")
	r.ServeHTTP(w, req)
	if w.Code != 401 {
		t.Errorf("status = %d, want 401", w.Code)
	}
}

func TestAuthRequired_AcceptsValidToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	jm := auth.NewJWTManager("this-is-a-32-byte-secret-key-1234", time.Hour)
	uid := uuid.New()
	tok, _ := jm.Generate(uid, "x@y.com")

	r := gin.New()
	r.Use(AuthRequired(jm))
	var capturedID uuid.UUID
	r.GET("/", func(c *gin.Context) {
		v, _ := c.Get(UserIDKey)
		capturedID, _ = v.(uuid.UUID)
		c.Status(200)
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	r.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Errorf("status = %d, want 200", w.Code)
	}
	if capturedID != uid {
		t.Errorf("user id = %v, want %v", capturedID, uid)
	}
}
```

- [ ] **Step 2: Rodar — falha**

Run: `go test ./internal/middleware/...`
Expected: erro de compilação.

- [ ] **Step 3: Implementar**

Conteúdo de `internal/middleware/auth.go`:
```go
package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/dapjw/taskmanager/internal/auth"
)

const (
	UserIDKey    = "user_id"
	UserEmailKey = "user_email"
)

func AuthRequired(jm *auth.JWTManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.GetHeader("Authorization")
		if !strings.HasPrefix(h, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": "missing or malformed authorization header",
			})
			return
		}
		token := strings.TrimPrefix(h, "Bearer ")
		claims, err := jm.Parse(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": "invalid token",
			})
			return
		}
		c.Set(UserIDKey, claims.UserID)
		c.Set(UserEmailKey, claims.Email)
		c.Next()
	}
}
```

- [ ] **Step 4: Rodar — passa**

Run: `go test ./internal/middleware/... -v`
Expected: PASS para todos.

- [ ] **Step 5: Commit**

```bash
git add internal/middleware/auth.go internal/middleware/auth_test.go
git commit -m "feat(middleware): auth required (jwt bearer)"
```

---

## Phase 3 — User feature

### Task 15: User — model, DTOs, repository (interface + GORM)

**Files:**
- Create: `internal/user/model.go`
- Create: `internal/user/dto.go`
- Create: `internal/user/repository.go`
- Create: `internal/user/repository_integration_test.go`

- [ ] **Step 1: Adicionar dep testcontainers**

Run:
```bash
go get github.com/testcontainers/testcontainers-go github.com/testcontainers/testcontainers-go/modules/postgres
```

- [ ] **Step 2: Criar `model.go`**

Conteúdo:
```go
package user

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID        uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	Email     string         `gorm:"uniqueIndex;not null" json:"email"`
	Password  string         `gorm:"not null" json:"-"`
	Name      string         `gorm:"not null" json:"name"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return nil
}

func (User) TableName() string { return "users" }
```

- [ ] **Step 3: Criar `dto.go`**

Conteúdo:
```go
package user

import "github.com/google/uuid"

type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8,max=72"`
	Name     string `json:"name" binding:"required,min=2,max=100"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type UpdateMeRequest struct {
	Email *string `json:"email,omitempty" binding:"omitempty,email"`
	Name  *string `json:"name,omitempty" binding:"omitempty,min=2,max=100"`
}

type Response struct {
	ID    uuid.UUID `json:"id"`
	Email string    `json:"email"`
	Name  string    `json:"name"`
}

func ToResponse(u *User) Response {
	return Response{ID: u.ID, Email: u.Email, Name: u.Name}
}

type AuthResponse struct {
	User  Response `json:"user"`
	Token string   `json:"token"`
}
```

- [ ] **Step 4: Criar `repository.go`**

Conteúdo:
```go
package user

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/dapjw/taskmanager/internal/httpx"
)

type Repository interface {
	Create(ctx context.Context, u *User) error
	GetByID(ctx context.Context, id uuid.UUID) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	Update(ctx context.Context, u *User) error
}

type gormRepo struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) Repository { return &gormRepo{db: db} }

func (r *gormRepo) Create(ctx context.Context, u *User) error {
	return r.db.WithContext(ctx).Create(u).Error
}

func (r *gormRepo) GetByID(ctx context.Context, id uuid.UUID) (*User, error) {
	var u User
	if err := r.db.WithContext(ctx).First(&u, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, httpx.ErrNotFound
		}
		return nil, err
	}
	return &u, nil
}

func (r *gormRepo) GetByEmail(ctx context.Context, email string) (*User, error) {
	var u User
	if err := r.db.WithContext(ctx).First(&u, "email = ?", email).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, httpx.ErrNotFound
		}
		return nil, err
	}
	return &u, nil
}

func (r *gormRepo) Update(ctx context.Context, u *User) error {
	return r.db.WithContext(ctx).Save(u).Error
}
```

- [ ] **Step 5: Criar helper de testcontainers** (vai ser reutilizado)

Create: `internal/testhelpers/postgres.go`

Conteúdo:
```go
//go:build integration

package testhelpers

import (
	"context"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	gormpostgres "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewPostgresDB(t *testing.T) *gorm.DB {
	t.Helper()
	ctx := context.Background()

	pgC, err := tcpostgres.Run(ctx,
		"postgres:16-alpine",
		tcpostgres.WithDatabase("test"),
		tcpostgres.WithUsername("test"),
		tcpostgres.WithPassword("test"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(60*time.Second)),
	)
	if err != nil {
		t.Fatalf("start postgres: %v", err)
	}
	t.Cleanup(func() { _ = pgC.Terminate(ctx) })

	dsn, err := pgC.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("dsn: %v", err)
	}

	_, callerFile, _, _ := runtime.Caller(0)
	migrationsDir := filepath.Join(filepath.Dir(callerFile), "..", "..", "migrations")
	m, err := migrate.New("file://"+filepath.ToSlash(migrationsDir), dsn)
	if err != nil {
		t.Fatalf("migrate.New: %v", err)
	}
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate up: %v", err)
	}

	db, err := gorm.Open(gormpostgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("gorm open: %v", err)
	}
	return db
}
```

Adicione deps:
```bash
go get github.com/golang-migrate/migrate/v4/database/postgres github.com/golang-migrate/migrate/v4/source/file
```

- [ ] **Step 6: Escrever teste de integração do user repo**

Conteúdo de `internal/user/repository_integration_test.go`:
```go
//go:build integration

package user_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/dapjw/taskmanager/internal/httpx"
	"github.com/dapjw/taskmanager/internal/testhelpers"
	"github.com/dapjw/taskmanager/internal/user"
)

func TestUserRepository_CreateAndGet(t *testing.T) {
	db := testhelpers.NewPostgresDB(t)
	repo := user.NewRepository(db)
	ctx := context.Background()

	u := &user.User{Email: "a@b.com", Password: "hashed", Name: "Alice"}
	if err := repo.Create(ctx, u); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if u.ID == uuid.Nil {
		t.Fatal("ID not assigned")
	}

	got, err := repo.GetByID(ctx, u.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.Email != "a@b.com" {
		t.Errorf("Email = %q", got.Email)
	}

	got2, err := repo.GetByEmail(ctx, "a@b.com")
	if err != nil {
		t.Fatalf("GetByEmail: %v", err)
	}
	if got2.ID != u.ID {
		t.Errorf("ID mismatch")
	}
}

func TestUserRepository_GetByEmail_NotFound(t *testing.T) {
	db := testhelpers.NewPostgresDB(t)
	repo := user.NewRepository(db)
	_, err := repo.GetByEmail(context.Background(), "nope@x.com")
	if err == nil || err.Error() != httpx.ErrNotFound.Error() {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}
```

- [ ] **Step 7: Rodar teste de integração**

Run:
```bash
go test -tags=integration ./internal/user/... -v -count=1
```
Expected: PASS. (Pode demorar na primeira vez por causa do pull da imagem do Postgres.)

- [ ] **Step 8: Commit**

```bash
git add internal/user/ internal/testhelpers/ go.mod go.sum
git commit -m "feat(user): model, dto, gorm repository with integration tests"
```

---

### Task 16: User service (register, login, get/update me)

**Files:**
- Create: `internal/user/service.go`
- Create: `internal/user/service_test.go`

- [ ] **Step 1: Escrever teste com mock de repo**

Conteúdo de `internal/user/service_test.go`:
```go
package user

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/dapjw/taskmanager/internal/auth"
	"github.com/dapjw/taskmanager/internal/httpx"
)

type fakeRepo struct {
	users map[uuid.UUID]*User
	byEmail map[string]*User
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{users: map[uuid.UUID]*User{}, byEmail: map[string]*User{}}
}

func (f *fakeRepo) Create(_ context.Context, u *User) error {
	if _, ok := f.byEmail[u.Email]; ok {
		return errors.New("duplicate")
	}
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	f.users[u.ID] = u
	f.byEmail[u.Email] = u
	return nil
}
func (f *fakeRepo) GetByID(_ context.Context, id uuid.UUID) (*User, error) {
	if u, ok := f.users[id]; ok {
		return u, nil
	}
	return nil, httpx.ErrNotFound
}
func (f *fakeRepo) GetByEmail(_ context.Context, email string) (*User, error) {
	if u, ok := f.byEmail[email]; ok {
		return u, nil
	}
	return nil, httpx.ErrNotFound
}
func (f *fakeRepo) Update(_ context.Context, u *User) error {
	f.users[u.ID] = u
	f.byEmail[u.Email] = u
	return nil
}

func newService() *Service {
	return NewService(newFakeRepo(), auth.NewJWTManager("this-is-a-32-byte-secret-key-1234", time.Hour))
}

func TestRegister_ReturnsTokenAndUser(t *testing.T) {
	s := newService()
	resp, err := s.Register(context.Background(), RegisterRequest{
		Email: "a@b.com", Password: "password1", Name: "Alice",
	})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if resp.Token == "" || resp.User.Email != "a@b.com" {
		t.Errorf("bad response: %+v", resp)
	}
}

func TestRegister_DuplicateEmail(t *testing.T) {
	s := newService()
	_, _ = s.Register(context.Background(), RegisterRequest{Email: "a@b.com", Password: "password1", Name: "A"})
	_, err := s.Register(context.Background(), RegisterRequest{Email: "a@b.com", Password: "password1", Name: "A"})
	if !errors.Is(err, httpx.ErrConflict) {
		t.Errorf("err = %v, want ErrConflict", err)
	}
}

func TestLogin_WrongPassword(t *testing.T) {
	s := newService()
	_, _ = s.Register(context.Background(), RegisterRequest{Email: "a@b.com", Password: "password1", Name: "A"})
	_, err := s.Login(context.Background(), LoginRequest{Email: "a@b.com", Password: "wrong"})
	if !errors.Is(err, httpx.ErrUnauthorized) {
		t.Errorf("err = %v, want ErrUnauthorized", err)
	}
}

func TestLogin_Success(t *testing.T) {
	s := newService()
	_, _ = s.Register(context.Background(), RegisterRequest{Email: "a@b.com", Password: "password1", Name: "A"})
	resp, err := s.Login(context.Background(), LoginRequest{Email: "a@b.com", Password: "password1"})
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if resp.Token == "" {
		t.Error("empty token")
	}
}

func TestUpdateMe(t *testing.T) {
	s := newService()
	r, _ := s.Register(context.Background(), RegisterRequest{Email: "a@b.com", Password: "password1", Name: "A"})
	newName := "Alice 2"
	updated, err := s.UpdateMe(context.Background(), r.User.ID, UpdateMeRequest{Name: &newName})
	if err != nil {
		t.Fatalf("UpdateMe: %v", err)
	}
	if updated.Name != "Alice 2" {
		t.Errorf("Name = %q", updated.Name)
	}
}
```

- [ ] **Step 2: Rodar — falha**

Run: `go test ./internal/user/...`
Expected: erro de compilação.

- [ ] **Step 3: Implementar `service.go`**

Conteúdo:
```go
package user

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/dapjw/taskmanager/internal/auth"
	"github.com/dapjw/taskmanager/internal/httpx"
)

type Service struct {
	repo Repository
	jm   *auth.JWTManager
}

func NewService(repo Repository, jm *auth.JWTManager) *Service {
	return &Service{repo: repo, jm: jm}
}

func (s *Service) Register(ctx context.Context, req RegisterRequest) (*AuthResponse, error) {
	existing, err := s.repo.GetByEmail(ctx, req.Email)
	if err != nil && !errors.Is(err, httpx.ErrNotFound) {
		return nil, err
	}
	if existing != nil {
		return nil, fmt.Errorf("%w: email already registered", httpx.ErrConflict)
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}
	u := &User{Email: req.Email, Password: hash, Name: req.Name}
	if err := s.repo.Create(ctx, u); err != nil {
		return nil, err
	}
	tok, err := s.jm.Generate(u.ID, u.Email)
	if err != nil {
		return nil, err
	}
	return &AuthResponse{User: ToResponse(u), Token: tok}, nil
}

func (s *Service) Login(ctx context.Context, req LoginRequest) (*AuthResponse, error) {
	u, err := s.repo.GetByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, httpx.ErrNotFound) {
			return nil, fmt.Errorf("%w: invalid credentials", httpx.ErrUnauthorized)
		}
		return nil, err
	}
	if err := auth.ComparePassword(u.Password, req.Password); err != nil {
		return nil, fmt.Errorf("%w: invalid credentials", httpx.ErrUnauthorized)
	}
	tok, err := s.jm.Generate(u.ID, u.Email)
	if err != nil {
		return nil, err
	}
	return &AuthResponse{User: ToResponse(u), Token: tok}, nil
}

func (s *Service) GetMe(ctx context.Context, id uuid.UUID) (*Response, error) {
	u, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	r := ToResponse(u)
	return &r, nil
}

func (s *Service) UpdateMe(ctx context.Context, id uuid.UUID, req UpdateMeRequest) (*Response, error) {
	u, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.Email != nil {
		u.Email = *req.Email
	}
	if req.Name != nil {
		u.Name = *req.Name
	}
	if err := s.repo.Update(ctx, u); err != nil {
		return nil, err
	}
	r := ToResponse(u)
	return &r, nil
}
```

- [ ] **Step 4: Rodar — passa**

Run: `go test ./internal/user/... -v`
Expected: PASS para todos os testes unitários.

- [ ] **Step 5: Commit**

```bash
git add internal/user/service.go internal/user/service_test.go
git commit -m "feat(user): service with register, login, get/update me"
```

---

### Task 17: User handler + routes

**Files:**
- Create: `internal/user/handler.go`
- Create: `internal/user/routes.go`

- [ ] **Step 1: Implementar `handler.go`**

Conteúdo:
```go
package user

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/dapjw/taskmanager/internal/httpx"
	"github.com/dapjw/taskmanager/internal/middleware"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, mapBindErr(err))
		return
	}
	resp, err := h.svc.Register(c.Request.Context(), req)
	if err != nil {
		httpx.WriteError(c, err)
		return
	}
	httpx.Created(c, resp)
}

func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, mapBindErr(err))
		return
	}
	resp, err := h.svc.Login(c.Request.Context(), req)
	if err != nil {
		httpx.WriteError(c, err)
		return
	}
	httpx.OK(c, resp)
}

func (h *Handler) GetMe(c *gin.Context) {
	uid, _ := c.Get(middleware.UserIDKey)
	id, _ := uid.(uuid.UUID)
	r, err := h.svc.GetMe(c.Request.Context(), id)
	if err != nil {
		httpx.WriteError(c, err)
		return
	}
	httpx.OK(c, r)
}

func (h *Handler) UpdateMe(c *gin.Context) {
	uid, _ := c.Get(middleware.UserIDKey)
	id, _ := uid.(uuid.UUID)
	var req UpdateMeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, mapBindErr(err))
		return
	}
	r, err := h.svc.UpdateMe(c.Request.Context(), id, req)
	if err != nil {
		httpx.WriteError(c, err)
		return
	}
	httpx.OK(c, r)
}

func mapBindErr(err error) error {
	return httpx.ErrInvalidInput
}
```

- [ ] **Step 2: Implementar `routes.go`**

Conteúdo:
```go
package user

import "github.com/gin-gonic/gin"

func RegisterPublicRoutes(rg *gin.RouterGroup, h *Handler) {
	g := rg.Group("/auth")
	g.POST("/register", h.Register)
	g.POST("/login", h.Login)
}

func RegisterProtectedRoutes(rg *gin.RouterGroup, h *Handler) {
	g := rg.Group("/users")
	g.GET("/me", h.GetMe)
	g.PATCH("/me", h.UpdateMe)
}
```

- [ ] **Step 3: Atualizar `main.go` para incluir user feature**

Substitua o conteúdo de `cmd/api/main.go` por:
```go
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"github.com/dapjw/taskmanager/internal/auth"
	"github.com/dapjw/taskmanager/internal/config"
	"github.com/dapjw/taskmanager/internal/database"
	"github.com/dapjw/taskmanager/internal/middleware"
	"github.com/dapjw/taskmanager/internal/user"
)

func main() {
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		slog.Error("config load failed", "err", err)
		os.Exit(1)
	}

	var handler slog.Handler
	if cfg.AppEnv == "production" {
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: parseLevel(cfg.LogLevel)})
	} else {
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: parseLevel(cfg.LogLevel)})
	}
	logger := slog.New(handler)
	slog.SetDefault(logger)

	db, err := database.Connect(cfg.DatabaseURL, cfg.AppEnv)
	if err != nil {
		logger.Error("db connect failed", "err", err)
		os.Exit(1)
	}
	defer func() { _ = database.Close(db) }()

	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(
		middleware.RequestID(),
		middleware.Logger(logger),
		middleware.Recovery(logger),
		middleware.CORS(cfg.CORSOrigins),
	)

	r.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	r.GET("/readyz", func(c *gin.Context) {
		sqlDB, err := db.DB()
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "db_error"})
			return
		}
		if err := sqlDB.Ping(); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "db_unreachable"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	jm := auth.NewJWTManager(cfg.JWTSecret, cfg.JWTTTL)

	userRepo := user.NewRepository(db)
	userSvc := user.NewService(userRepo, jm)
	userHandler := user.NewHandler(userSvc)

	api := r.Group("/api/v1")
	user.RegisterPublicRoutes(api, userHandler)

	authed := r.Group("/api/v1")
	authed.Use(middleware.AuthRequired(jm))
	user.RegisterProtectedRoutes(authed, userHandler)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		logger.Info("server starting", "port", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server failed", "err", err)
			os.Exit(1)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()

	logger.Info("shutdown requested")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("shutdown error", "err", err)
	}
	logger.Info("shutdown complete")
}

func parseLevel(s string) slog.Level {
	switch s {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
```

- [ ] **Step 4: Compilar e testar manualmente**

Run:
```bash
go build ./...
go run ./cmd/api
```
Em outro terminal:
```bash
# register
curl -i -X POST http://localhost:8080/api/v1/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"email":"alice@example.com","password":"password1","name":"Alice"}'

# login (capture token)
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"alice@example.com","password":"password1"}' | jq -r .data.token)

# get me
curl -i http://localhost:8080/api/v1/users/me -H "Authorization: Bearer $TOKEN"

# unauthorized
curl -i http://localhost:8080/api/v1/users/me
```
Expected:
- register → `201 Created` com `{data:{user,token}}`
- login → `200` com token
- get me → `200` com user
- sem token → `401`

- [ ] **Step 5: Commit**

```bash
git add internal/user/handler.go internal/user/routes.go cmd/api/main.go
git commit -m "feat(user): handler + routes wired into main"
```

---

## Phase 4 — Project feature

### Task 18: Projects migration

**Files:**
- Create: `migrations/0002_create_projects.up.sql`
- Create: `migrations/0002_create_projects.down.sql`

- [ ] **Step 1: Criar migration up**

Conteúdo de `0002_create_projects.up.sql`:
```sql
CREATE TABLE projects (
    id          UUID PRIMARY KEY,
    owner_id    UUID NOT NULL REFERENCES users(id),
    name        TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at  TIMESTAMPTZ
);

CREATE INDEX idx_projects_owner_id ON projects(owner_id);
CREATE INDEX idx_projects_deleted_at ON projects(deleted_at);
```

- [ ] **Step 2: Criar migration down**

Conteúdo de `0002_create_projects.down.sql`:
```sql
DROP TABLE IF EXISTS projects;
```

- [ ] **Step 3: Aplicar e verificar**

Run:
```bash
make migrate-up
docker compose exec postgres psql -U taskmanager -d taskmanager -c "\d projects"
```
Expected: tabela `projects` listada.

- [ ] **Step 4: Commit**

```bash
git add migrations/0002_*
git commit -m "feat(migrations): create projects table"
```

---

### Task 19: Project — model, DTOs, repository

**Files:**
- Create: `internal/project/model.go`
- Create: `internal/project/dto.go`
- Create: `internal/project/repository.go`
- Create: `internal/project/repository_integration_test.go`

- [ ] **Step 1: Criar `model.go`**

Conteúdo:
```go
package project

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Project struct {
	ID          uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	OwnerID     uuid.UUID      `gorm:"type:uuid;not null;index" json:"owner_id"`
	Name        string         `gorm:"not null" json:"name"`
	Description string         `gorm:"not null;default:''" json:"description"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

func (p *Project) BeforeCreate(tx *gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return nil
}

func (Project) TableName() string { return "projects" }
```

- [ ] **Step 2: Criar `dto.go`**

Conteúdo:
```go
package project

import (
	"time"

	"github.com/google/uuid"
)

type CreateRequest struct {
	Name        string `json:"name" binding:"required,min=1,max=200"`
	Description string `json:"description" binding:"max=2000"`
}

type UpdateRequest struct {
	Name        *string `json:"name,omitempty" binding:"omitempty,min=1,max=200"`
	Description *string `json:"description,omitempty" binding:"omitempty,max=2000"`
}

type Response struct {
	ID          uuid.UUID `json:"id"`
	OwnerID     uuid.UUID `json:"owner_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func ToResponse(p *Project) Response {
	return Response{
		ID: p.ID, OwnerID: p.OwnerID,
		Name: p.Name, Description: p.Description,
		CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
	}
}
```

- [ ] **Step 3: Criar `repository.go`**

Conteúdo:
```go
package project

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/dapjw/taskmanager/internal/httpx"
)

type Repository interface {
	Create(ctx context.Context, p *Project) error
	GetByID(ctx context.Context, id uuid.UUID) (*Project, error)
	ListByOwner(ctx context.Context, ownerID uuid.UUID, limit, offset int) ([]Project, int64, error)
	Update(ctx context.Context, p *Project) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type gormRepo struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) Repository { return &gormRepo{db: db} }

func (r *gormRepo) Create(ctx context.Context, p *Project) error {
	return r.db.WithContext(ctx).Create(p).Error
}

func (r *gormRepo) GetByID(ctx context.Context, id uuid.UUID) (*Project, error) {
	var p Project
	if err := r.db.WithContext(ctx).First(&p, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, httpx.ErrNotFound
		}
		return nil, err
	}
	return &p, nil
}

func (r *gormRepo) ListByOwner(ctx context.Context, ownerID uuid.UUID, limit, offset int) ([]Project, int64, error) {
	var items []Project
	var total int64
	q := r.db.WithContext(ctx).Model(&Project{}).Where("owner_id = ?", ownerID)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := q.Order("created_at DESC").Limit(limit).Offset(offset).Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *gormRepo) Update(ctx context.Context, p *Project) error {
	return r.db.WithContext(ctx).Save(p).Error
}

func (r *gormRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&Project{}, "id = ?", id).Error
}
```

- [ ] **Step 4: Teste de integração**

Conteúdo de `internal/project/repository_integration_test.go`:
```go
//go:build integration

package project_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/dapjw/taskmanager/internal/project"
	"github.com/dapjw/taskmanager/internal/testhelpers"
	"github.com/dapjw/taskmanager/internal/user"
)

func TestProjectRepository_CRUD(t *testing.T) {
	db := testhelpers.NewPostgresDB(t)

	// criar um user (FK constraint)
	uRepo := user.NewRepository(db)
	u := &user.User{Email: "o@x.com", Password: "h", Name: "Owner"}
	if err := uRepo.Create(context.Background(), u); err != nil {
		t.Fatalf("create user: %v", err)
	}

	repo := project.NewRepository(db)
	ctx := context.Background()

	p := &project.Project{OwnerID: u.ID, Name: "P1", Description: "d"}
	if err := repo.Create(ctx, p); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if p.ID == uuid.Nil {
		t.Fatal("ID not assigned")
	}

	got, err := repo.GetByID(ctx, p.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.Name != "P1" {
		t.Errorf("Name = %q", got.Name)
	}

	items, total, err := repo.ListByOwner(ctx, u.ID, 10, 0)
	if err != nil {
		t.Fatalf("ListByOwner: %v", err)
	}
	if total != 1 || len(items) != 1 {
		t.Errorf("got total=%d len=%d, want 1/1", total, len(items))
	}

	got.Name = "P1 updated"
	if err := repo.Update(ctx, got); err != nil {
		t.Fatalf("Update: %v", err)
	}

	if err := repo.Delete(ctx, p.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := repo.GetByID(ctx, p.ID); err == nil {
		t.Error("expected not found after delete")
	}
}
```

- [ ] **Step 5: Rodar**

Run: `go test -tags=integration ./internal/project/... -v -count=1`
Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add internal/project/
git commit -m "feat(project): model, dto, repository with integration tests"
```

---

### Task 20: Project service (CRUD com ownership)

**Files:**
- Create: `internal/project/service.go`
- Create: `internal/project/service_test.go`

- [ ] **Step 1: Escrever teste com mock**

Conteúdo de `internal/project/service_test.go`:
```go
package project

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/dapjw/taskmanager/internal/httpx"
)

type fakeRepo struct {
	items map[uuid.UUID]*Project
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{items: map[uuid.UUID]*Project{}}
}

func (f *fakeRepo) Create(_ context.Context, p *Project) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	f.items[p.ID] = p
	return nil
}
func (f *fakeRepo) GetByID(_ context.Context, id uuid.UUID) (*Project, error) {
	if p, ok := f.items[id]; ok {
		return p, nil
	}
	return nil, httpx.ErrNotFound
}
func (f *fakeRepo) ListByOwner(_ context.Context, owner uuid.UUID, limit, offset int) ([]Project, int64, error) {
	var out []Project
	for _, p := range f.items {
		if p.OwnerID == owner {
			out = append(out, *p)
		}
	}
	return out, int64(len(out)), nil
}
func (f *fakeRepo) Update(_ context.Context, p *Project) error {
	f.items[p.ID] = p
	return nil
}
func (f *fakeRepo) Delete(_ context.Context, id uuid.UUID) error {
	delete(f.items, id)
	return nil
}

func TestProjectService_CreateAndGet(t *testing.T) {
	s := NewService(newFakeRepo())
	owner := uuid.New()
	r, err := s.Create(context.Background(), owner, CreateRequest{Name: "P", Description: "d"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if r.OwnerID != owner || r.Name != "P" {
		t.Errorf("bad: %+v", r)
	}

	got, err := s.Get(context.Background(), owner, r.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.ID != r.ID {
		t.Error("ID mismatch")
	}
}

func TestProjectService_Get_ForbiddenForOther(t *testing.T) {
	s := NewService(newFakeRepo())
	owner := uuid.New()
	other := uuid.New()
	r, _ := s.Create(context.Background(), owner, CreateRequest{Name: "P"})
	_, err := s.Get(context.Background(), other, r.ID)
	if !errors.Is(err, httpx.ErrForbidden) {
		t.Errorf("err = %v, want ErrForbidden", err)
	}
}

func TestProjectService_List_OnlyOwn(t *testing.T) {
	s := NewService(newFakeRepo())
	a := uuid.New()
	b := uuid.New()
	_, _ = s.Create(context.Background(), a, CreateRequest{Name: "A1"})
	_, _ = s.Create(context.Background(), a, CreateRequest{Name: "A2"})
	_, _ = s.Create(context.Background(), b, CreateRequest{Name: "B1"})

	items, total, err := s.List(context.Background(), a, 10, 0)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if total != 2 || len(items) != 2 {
		t.Errorf("got %d/%d, want 2/2", len(items), total)
	}
}

func TestProjectService_Update_RequiresOwner(t *testing.T) {
	s := NewService(newFakeRepo())
	owner := uuid.New()
	r, _ := s.Create(context.Background(), owner, CreateRequest{Name: "P"})
	newName := "P2"
	_, err := s.Update(context.Background(), uuid.New(), r.ID, UpdateRequest{Name: &newName})
	if !errors.Is(err, httpx.ErrForbidden) {
		t.Errorf("err = %v, want ErrForbidden", err)
	}
}

func TestProjectService_Delete(t *testing.T) {
	s := NewService(newFakeRepo())
	owner := uuid.New()
	r, _ := s.Create(context.Background(), owner, CreateRequest{Name: "P"})
	if err := s.Delete(context.Background(), owner, r.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	_, err := s.Get(context.Background(), owner, r.ID)
	if !errors.Is(err, httpx.ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}
```

- [ ] **Step 2: Rodar — falha**

Run: `go test ./internal/project/...`
Expected: erro de compilação.

- [ ] **Step 3: Implementar `service.go`**

Conteúdo:
```go
package project

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/dapjw/taskmanager/internal/httpx"
)

type Service struct{ repo Repository }

func NewService(repo Repository) *Service { return &Service{repo: repo} }

func (s *Service) Create(ctx context.Context, ownerID uuid.UUID, req CreateRequest) (*Response, error) {
	p := &Project{OwnerID: ownerID, Name: req.Name, Description: req.Description}
	if err := s.repo.Create(ctx, p); err != nil {
		return nil, err
	}
	r := ToResponse(p)
	return &r, nil
}

func (s *Service) Get(ctx context.Context, ownerID, id uuid.UUID) (*Response, error) {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if p.OwnerID != ownerID {
		return nil, fmt.Errorf("%w: not the owner", httpx.ErrForbidden)
	}
	r := ToResponse(p)
	return &r, nil
}

func (s *Service) List(ctx context.Context, ownerID uuid.UUID, limit, offset int) ([]Response, int64, error) {
	items, total, err := s.repo.ListByOwner(ctx, ownerID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	resp := make([]Response, len(items))
	for i := range items {
		resp[i] = ToResponse(&items[i])
	}
	return resp, total, nil
}

func (s *Service) Update(ctx context.Context, ownerID, id uuid.UUID, req UpdateRequest) (*Response, error) {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if p.OwnerID != ownerID {
		return nil, fmt.Errorf("%w: not the owner", httpx.ErrForbidden)
	}
	if req.Name != nil {
		p.Name = *req.Name
	}
	if req.Description != nil {
		p.Description = *req.Description
	}
	if err := s.repo.Update(ctx, p); err != nil {
		return nil, err
	}
	r := ToResponse(p)
	return &r, nil
}

func (s *Service) Delete(ctx context.Context, ownerID, id uuid.UUID) error {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if p.OwnerID != ownerID {
		return fmt.Errorf("%w: not the owner", httpx.ErrForbidden)
	}
	return s.repo.Delete(ctx, id)
}
```

- [ ] **Step 4: Rodar — passa**

Run: `go test ./internal/project/... -v`
Expected: PASS para os testes unitários.

- [ ] **Step 5: Commit**

```bash
git add internal/project/service.go internal/project/service_test.go
git commit -m "feat(project): service with ownership-based crud"
```

---

### Task 21: Project handler + routes + wire em main

**Files:**
- Create: `internal/project/handler.go`
- Create: `internal/project/routes.go`
- Modify: `cmd/api/main.go`

- [ ] **Step 1: Implementar `handler.go`**

Conteúdo:
```go
package project

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/dapjw/taskmanager/internal/httpx"
	"github.com/dapjw/taskmanager/internal/middleware"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) ownerID(c *gin.Context) uuid.UUID {
	v, _ := c.Get(middleware.UserIDKey)
	id, _ := v.(uuid.UUID)
	return id
}

func (h *Handler) Create(c *gin.Context) {
	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, httpx.ErrInvalidInput)
		return
	}
	r, err := h.svc.Create(c.Request.Context(), h.ownerID(c), req)
	if err != nil {
		httpx.WriteError(c, err)
		return
	}
	httpx.Created(c, r)
}

func (h *Handler) List(c *gin.Context) {
	p := httpx.ParsePagination(c)
	items, total, err := h.svc.List(c.Request.Context(), h.ownerID(c), p.Limit, p.Offset())
	if err != nil {
		httpx.WriteError(c, err)
		return
	}
	httpx.List(c, items, httpx.Meta{Page: p.Page, Limit: p.Limit, Total: total})
}

func (h *Handler) Get(c *gin.Context) {
	id, err := uuid.Parse(c.Param("projectID"))
	if err != nil {
		httpx.WriteError(c, httpx.ErrInvalidInput)
		return
	}
	r, err := h.svc.Get(c.Request.Context(), h.ownerID(c), id)
	if err != nil {
		httpx.WriteError(c, err)
		return
	}
	httpx.OK(c, r)
}

func (h *Handler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("projectID"))
	if err != nil {
		httpx.WriteError(c, httpx.ErrInvalidInput)
		return
	}
	var req UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, httpx.ErrInvalidInput)
		return
	}
	r, err := h.svc.Update(c.Request.Context(), h.ownerID(c), id, req)
	if err != nil {
		httpx.WriteError(c, err)
		return
	}
	httpx.OK(c, r)
}

func (h *Handler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("projectID"))
	if err != nil {
		httpx.WriteError(c, httpx.ErrInvalidInput)
		return
	}
	if err := h.svc.Delete(c.Request.Context(), h.ownerID(c), id); err != nil {
		httpx.WriteError(c, err)
		return
	}
	httpx.NoContent(c)
}
```

- [ ] **Step 2: Implementar `routes.go`**

Conteúdo:
```go
package project

import "github.com/gin-gonic/gin"

func RegisterRoutes(rg *gin.RouterGroup, h *Handler) {
	g := rg.Group("/projects")
	g.GET("", h.List)
	g.POST("", h.Create)
	g.GET("/:projectID", h.Get)
	g.PATCH("/:projectID", h.Update)
	g.DELETE("/:projectID", h.Delete)
}
```

- [ ] **Step 3: Atualizar `main.go`**

Adicione no `main.go`, depois das linhas que criam o user wiring:
```go
	projectRepo := project.NewRepository(db)
	projectSvc := project.NewService(projectRepo)
	projectHandler := project.NewHandler(projectSvc)
	project.RegisterRoutes(authed, projectHandler)
```
E adicione o import `"github.com/dapjw/taskmanager/internal/project"`.

- [ ] **Step 4: Smoke test manual**

Run: `go run ./cmd/api`. Em outro terminal (use o `$TOKEN` da Task 17, faça login novamente se preciso):

```bash
# criar
curl -i -X POST http://localhost:8080/api/v1/projects \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"name":"Primeiro","description":"x"}'

# listar
curl -i http://localhost:8080/api/v1/projects -H "Authorization: Bearer $TOKEN"
```
Expected: 201 e 200 com `data`/`meta`.

- [ ] **Step 5: Commit**

```bash
git add internal/project/handler.go internal/project/routes.go cmd/api/main.go
git commit -m "feat(project): handler + routes wired"
```

---

## Phase 5 — Task feature

### Task 22: Tasks migration

**Files:**
- Create: `migrations/0003_create_tasks.up.sql`
- Create: `migrations/0003_create_tasks.down.sql`

- [ ] **Step 1: Up**

Conteúdo de `0003_create_tasks.up.sql`:
```sql
CREATE TYPE task_status   AS ENUM ('todo','in_progress','done');
CREATE TYPE task_priority AS ENUM ('low','medium','high');

CREATE TABLE tasks (
    id          UUID PRIMARY KEY,
    project_id  UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    title       TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    status      task_status NOT NULL DEFAULT 'todo',
    priority    task_priority NOT NULL DEFAULT 'medium',
    due_date    TIMESTAMPTZ,
    assigned_to UUID REFERENCES users(id),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at  TIMESTAMPTZ
);

CREATE INDEX idx_tasks_project_id  ON tasks(project_id);
CREATE INDEX idx_tasks_assigned_to ON tasks(assigned_to);
CREATE INDEX idx_tasks_status      ON tasks(status);
CREATE INDEX idx_tasks_deleted_at  ON tasks(deleted_at);
```

- [ ] **Step 2: Down**

Conteúdo de `0003_create_tasks.down.sql`:
```sql
DROP TABLE IF EXISTS tasks;
DROP TYPE IF EXISTS task_priority;
DROP TYPE IF EXISTS task_status;
```

- [ ] **Step 3: Aplicar**

Run:
```bash
make migrate-up
docker compose exec postgres psql -U taskmanager -d taskmanager -c "\d tasks"
```
Expected: tabela criada.

- [ ] **Step 4: Commit**

```bash
git add migrations/0003_*
git commit -m "feat(migrations): create tasks table with enums"
```

---

### Task 23: Task — model, DTOs, repository

**Files:**
- Create: `internal/task/model.go`
- Create: `internal/task/dto.go`
- Create: `internal/task/repository.go`
- Create: `internal/task/repository_integration_test.go`

- [ ] **Step 1: `model.go`**

Conteúdo:
```go
package task

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Status string

const (
	StatusTodo       Status = "todo"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
)

type Priority string

const (
	PriorityLow    Priority = "low"
	PriorityMedium Priority = "medium"
	PriorityHigh   Priority = "high"
)

type Task struct {
	ID          uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	ProjectID   uuid.UUID      `gorm:"type:uuid;not null;index" json:"project_id"`
	Title       string         `gorm:"not null" json:"title"`
	Description string         `gorm:"not null;default:''" json:"description"`
	Status      Status         `gorm:"type:task_status;not null;default:'todo'" json:"status"`
	Priority    Priority       `gorm:"type:task_priority;not null;default:'medium'" json:"priority"`
	DueDate     *time.Time     `json:"due_date,omitempty"`
	AssignedTo  *uuid.UUID     `gorm:"type:uuid" json:"assigned_to,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

func (t *Task) BeforeCreate(tx *gorm.DB) error {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}
	return nil
}

func (Task) TableName() string { return "tasks" }
```

- [ ] **Step 2: `dto.go`**

Conteúdo:
```go
package task

import (
	"time"

	"github.com/google/uuid"
)

type CreateRequest struct {
	Title       string     `json:"title" binding:"required,min=1,max=200"`
	Description string     `json:"description" binding:"max=5000"`
	Status      Status     `json:"status" binding:"omitempty,oneof=todo in_progress done"`
	Priority    Priority   `json:"priority" binding:"omitempty,oneof=low medium high"`
	DueDate     *time.Time `json:"due_date,omitempty"`
	AssignedTo  *uuid.UUID `json:"assigned_to,omitempty"`
}

type UpdateRequest struct {
	Title       *string    `json:"title,omitempty" binding:"omitempty,min=1,max=200"`
	Description *string    `json:"description,omitempty" binding:"omitempty,max=5000"`
	Status      *Status    `json:"status,omitempty" binding:"omitempty,oneof=todo in_progress done"`
	Priority    *Priority  `json:"priority,omitempty" binding:"omitempty,oneof=low medium high"`
	DueDate     *time.Time `json:"due_date,omitempty"`
	AssignedTo  *uuid.UUID `json:"assigned_to,omitempty"`
}

type Filter struct {
	Status     *Status
	Priority   *Priority
	AssignedTo *uuid.UUID
}

type Response struct {
	ID          uuid.UUID  `json:"id"`
	ProjectID   uuid.UUID  `json:"project_id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Status      Status     `json:"status"`
	Priority    Priority   `json:"priority"`
	DueDate     *time.Time `json:"due_date,omitempty"`
	AssignedTo  *uuid.UUID `json:"assigned_to,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

func ToResponse(t *Task) Response {
	return Response{
		ID: t.ID, ProjectID: t.ProjectID,
		Title: t.Title, Description: t.Description,
		Status: t.Status, Priority: t.Priority,
		DueDate: t.DueDate, AssignedTo: t.AssignedTo,
		CreatedAt: t.CreatedAt, UpdatedAt: t.UpdatedAt,
	}
}
```

- [ ] **Step 3: `repository.go`**

Conteúdo:
```go
package task

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/dapjw/taskmanager/internal/httpx"
)

type Repository interface {
	Create(ctx context.Context, t *Task) error
	GetByID(ctx context.Context, id uuid.UUID) (*Task, error)
	ListByProject(ctx context.Context, projectID uuid.UUID, f Filter, limit, offset int) ([]Task, int64, error)
	Update(ctx context.Context, t *Task) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type gormRepo struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) Repository { return &gormRepo{db: db} }

func (r *gormRepo) Create(ctx context.Context, t *Task) error {
	return r.db.WithContext(ctx).Create(t).Error
}

func (r *gormRepo) GetByID(ctx context.Context, id uuid.UUID) (*Task, error) {
	var t Task
	if err := r.db.WithContext(ctx).First(&t, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, httpx.ErrNotFound
		}
		return nil, err
	}
	return &t, nil
}

func (r *gormRepo) ListByProject(ctx context.Context, projectID uuid.UUID, f Filter, limit, offset int) ([]Task, int64, error) {
	q := r.db.WithContext(ctx).Model(&Task{}).Where("project_id = ?", projectID)
	if f.Status != nil {
		q = q.Where("status = ?", *f.Status)
	}
	if f.Priority != nil {
		q = q.Where("priority = ?", *f.Priority)
	}
	if f.AssignedTo != nil {
		q = q.Where("assigned_to = ?", *f.AssignedTo)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var items []Task
	if err := q.Order("created_at DESC").Limit(limit).Offset(offset).Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *gormRepo) Update(ctx context.Context, t *Task) error {
	return r.db.WithContext(ctx).Save(t).Error
}

func (r *gormRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&Task{}, "id = ?", id).Error
}
```

- [ ] **Step 4: Teste de integração**

Conteúdo de `internal/task/repository_integration_test.go`:
```go
//go:build integration

package task_test

import (
	"context"
	"testing"

	"github.com/dapjw/taskmanager/internal/project"
	"github.com/dapjw/taskmanager/internal/task"
	"github.com/dapjw/taskmanager/internal/testhelpers"
	"github.com/dapjw/taskmanager/internal/user"
)

func TestTaskRepository_CRUDAndFilter(t *testing.T) {
	db := testhelpers.NewPostgresDB(t)
	ctx := context.Background()

	u := &user.User{Email: "o@x.com", Password: "h", Name: "O"}
	_ = user.NewRepository(db).Create(ctx, u)
	p := &project.Project{OwnerID: u.ID, Name: "P"}
	_ = project.NewRepository(db).Create(ctx, p)

	repo := task.NewRepository(db)
	for i, st := range []task.Status{task.StatusTodo, task.StatusInProgress, task.StatusDone} {
		_ = i
		if err := repo.Create(ctx, &task.Task{ProjectID: p.ID, Title: string(st), Status: st, Priority: task.PriorityMedium}); err != nil {
			t.Fatalf("create: %v", err)
		}
	}

	doneStatus := task.StatusDone
	items, total, err := repo.ListByProject(ctx, p.ID, task.Filter{Status: &doneStatus}, 10, 0)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if total != 1 || len(items) != 1 {
		t.Errorf("got %d/%d, want 1/1", len(items), total)
	}
}
```

- [ ] **Step 5: Rodar**

Run: `go test -tags=integration ./internal/task/... -v -count=1`
Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add internal/task/
git commit -m "feat(task): model, dto, repository with filters"
```

---

### Task 24: Task service (CRUD + ownership via project)

**Files:**
- Create: `internal/task/service.go`
- Create: `internal/task/service_test.go`

- [ ] **Step 1: Escrever teste com mocks**

Conteúdo de `internal/task/service_test.go`:
```go
package task

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/dapjw/taskmanager/internal/httpx"
	"github.com/dapjw/taskmanager/internal/project"
)

type fakeTaskRepo struct {
	items map[uuid.UUID]*Task
}

func newFakeTaskRepo() *fakeTaskRepo {
	return &fakeTaskRepo{items: map[uuid.UUID]*Task{}}
}

func (f *fakeTaskRepo) Create(_ context.Context, t *Task) error {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}
	f.items[t.ID] = t
	return nil
}
func (f *fakeTaskRepo) GetByID(_ context.Context, id uuid.UUID) (*Task, error) {
	if t, ok := f.items[id]; ok {
		return t, nil
	}
	return nil, httpx.ErrNotFound
}
func (f *fakeTaskRepo) ListByProject(_ context.Context, pid uuid.UUID, _ Filter, _, _ int) ([]Task, int64, error) {
	var out []Task
	for _, t := range f.items {
		if t.ProjectID == pid {
			out = append(out, *t)
		}
	}
	return out, int64(len(out)), nil
}
func (f *fakeTaskRepo) Update(_ context.Context, t *Task) error { f.items[t.ID] = t; return nil }
func (f *fakeTaskRepo) Delete(_ context.Context, id uuid.UUID) error {
	delete(f.items, id)
	return nil
}

type fakeProjRepo struct {
	items map[uuid.UUID]*project.Project
}

func newFakeProjRepo() *fakeProjRepo {
	return &fakeProjRepo{items: map[uuid.UUID]*project.Project{}}
}
func (f *fakeProjRepo) Create(_ context.Context, p *project.Project) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	f.items[p.ID] = p
	return nil
}
func (f *fakeProjRepo) GetByID(_ context.Context, id uuid.UUID) (*project.Project, error) {
	if p, ok := f.items[id]; ok {
		return p, nil
	}
	return nil, httpx.ErrNotFound
}
func (f *fakeProjRepo) ListByOwner(_ context.Context, _ uuid.UUID, _, _ int) ([]project.Project, int64, error) {
	return nil, 0, nil
}
func (f *fakeProjRepo) Update(_ context.Context, p *project.Project) error {
	f.items[p.ID] = p
	return nil
}
func (f *fakeProjRepo) Delete(_ context.Context, id uuid.UUID) error {
	delete(f.items, id)
	return nil
}

func setup(t *testing.T) (*Service, uuid.UUID, uuid.UUID) {
	t.Helper()
	owner := uuid.New()
	pr := newFakeProjRepo()
	pid := uuid.New()
	_ = pr.Create(context.Background(), &project.Project{ID: pid, OwnerID: owner, Name: "P"})
	s := NewService(newFakeTaskRepo(), pr)
	return s, owner, pid
}

func TestTaskService_Create_AndGet(t *testing.T) {
	s, owner, pid := setup(t)
	r, err := s.Create(context.Background(), owner, pid, CreateRequest{Title: "T"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	got, err := s.Get(context.Background(), owner, r.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.Title != "T" {
		t.Errorf("Title = %q", got.Title)
	}
}

func TestTaskService_Create_ForbiddenForNonOwner(t *testing.T) {
	s, _, pid := setup(t)
	_, err := s.Create(context.Background(), uuid.New(), pid, CreateRequest{Title: "T"})
	if !errors.Is(err, httpx.ErrForbidden) {
		t.Errorf("err = %v, want ErrForbidden", err)
	}
}

func TestTaskService_Update_RequiresProjectOwner(t *testing.T) {
	s, owner, pid := setup(t)
	r, _ := s.Create(context.Background(), owner, pid, CreateRequest{Title: "T"})
	newTitle := "T2"
	_, err := s.Update(context.Background(), uuid.New(), r.ID, UpdateRequest{Title: &newTitle})
	if !errors.Is(err, httpx.ErrForbidden) {
		t.Errorf("err = %v, want ErrForbidden", err)
	}
}

func TestTaskService_Delete(t *testing.T) {
	s, owner, pid := setup(t)
	r, _ := s.Create(context.Background(), owner, pid, CreateRequest{Title: "T"})
	if err := s.Delete(context.Background(), owner, r.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
}
```

- [ ] **Step 2: Rodar — falha**

Run: `go test ./internal/task/...`
Expected: erro de compilação.

- [ ] **Step 3: Implementar `service.go`**

Conteúdo:
```go
package task

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/dapjw/taskmanager/internal/httpx"
	"github.com/dapjw/taskmanager/internal/project"
)

type Service struct {
	repo     Repository
	projects project.Repository
}

func NewService(repo Repository, projects project.Repository) *Service {
	return &Service{repo: repo, projects: projects}
}

func (s *Service) ensureProjectOwnership(ctx context.Context, ownerID, projectID uuid.UUID) error {
	p, err := s.projects.GetByID(ctx, projectID)
	if err != nil {
		return err
	}
	if p.OwnerID != ownerID {
		return fmt.Errorf("%w: not project owner", httpx.ErrForbidden)
	}
	return nil
}

func (s *Service) Create(ctx context.Context, ownerID, projectID uuid.UUID, req CreateRequest) (*Response, error) {
	if err := s.ensureProjectOwnership(ctx, ownerID, projectID); err != nil {
		return nil, err
	}
	t := &Task{
		ProjectID: projectID,
		Title:     req.Title,
		Description: req.Description,
		Status:    defaultIfEmptyStatus(req.Status),
		Priority:  defaultIfEmptyPriority(req.Priority),
		DueDate:   req.DueDate,
		AssignedTo: req.AssignedTo,
	}
	if err := s.repo.Create(ctx, t); err != nil {
		return nil, err
	}
	r := ToResponse(t)
	return &r, nil
}

func (s *Service) Get(ctx context.Context, ownerID, id uuid.UUID) (*Response, error) {
	t, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := s.ensureProjectOwnership(ctx, ownerID, t.ProjectID); err != nil {
		return nil, err
	}
	r := ToResponse(t)
	return &r, nil
}

func (s *Service) List(ctx context.Context, ownerID, projectID uuid.UUID, f Filter, limit, offset int) ([]Response, int64, error) {
	if err := s.ensureProjectOwnership(ctx, ownerID, projectID); err != nil {
		return nil, 0, err
	}
	items, total, err := s.repo.ListByProject(ctx, projectID, f, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	resp := make([]Response, len(items))
	for i := range items {
		resp[i] = ToResponse(&items[i])
	}
	return resp, total, nil
}

func (s *Service) Update(ctx context.Context, ownerID, id uuid.UUID, req UpdateRequest) (*Response, error) {
	t, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := s.ensureProjectOwnership(ctx, ownerID, t.ProjectID); err != nil {
		return nil, err
	}
	if req.Title != nil {
		t.Title = *req.Title
	}
	if req.Description != nil {
		t.Description = *req.Description
	}
	if req.Status != nil {
		t.Status = *req.Status
	}
	if req.Priority != nil {
		t.Priority = *req.Priority
	}
	if req.DueDate != nil {
		t.DueDate = req.DueDate
	}
	if req.AssignedTo != nil {
		t.AssignedTo = req.AssignedTo
	}
	if err := s.repo.Update(ctx, t); err != nil {
		return nil, err
	}
	r := ToResponse(t)
	return &r, nil
}

func (s *Service) Delete(ctx context.Context, ownerID, id uuid.UUID) error {
	t, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if err := s.ensureProjectOwnership(ctx, ownerID, t.ProjectID); err != nil {
		return err
	}
	return s.repo.Delete(ctx, id)
}

func defaultIfEmptyStatus(s Status) Status {
	if s == "" {
		return StatusTodo
	}
	return s
}

func defaultIfEmptyPriority(p Priority) Priority {
	if p == "" {
		return PriorityMedium
	}
	return p
}
```

- [ ] **Step 4: Rodar — passa**

Run: `go test ./internal/task/... -v`
Expected: PASS para os testes unitários.

- [ ] **Step 5: Commit**

```bash
git add internal/task/service.go internal/task/service_test.go
git commit -m "feat(task): service with project-scoped ownership"
```

---

### Task 25: Task handler + routes + wire em main

**Files:**
- Create: `internal/task/handler.go`
- Create: `internal/task/routes.go`
- Modify: `cmd/api/main.go`

- [ ] **Step 1: `handler.go`**

Conteúdo:
```go
package task

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/dapjw/taskmanager/internal/httpx"
	"github.com/dapjw/taskmanager/internal/middleware"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) ownerID(c *gin.Context) uuid.UUID {
	v, _ := c.Get(middleware.UserIDKey)
	id, _ := v.(uuid.UUID)
	return id
}

func (h *Handler) List(c *gin.Context) {
	projectID, err := uuid.Parse(c.Param("projectID"))
	if err != nil {
		httpx.WriteError(c, httpx.ErrInvalidInput)
		return
	}
	f := parseFilter(c)
	p := httpx.ParsePagination(c)
	items, total, err := h.svc.List(c.Request.Context(), h.ownerID(c), projectID, f, p.Limit, p.Offset())
	if err != nil {
		httpx.WriteError(c, err)
		return
	}
	httpx.List(c, items, httpx.Meta{Page: p.Page, Limit: p.Limit, Total: total})
}

func (h *Handler) Create(c *gin.Context) {
	projectID, err := uuid.Parse(c.Param("projectID"))
	if err != nil {
		httpx.WriteError(c, httpx.ErrInvalidInput)
		return
	}
	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, httpx.ErrInvalidInput)
		return
	}
	r, err := h.svc.Create(c.Request.Context(), h.ownerID(c), projectID, req)
	if err != nil {
		httpx.WriteError(c, err)
		return
	}
	httpx.Created(c, r)
}

func (h *Handler) Get(c *gin.Context) {
	id, err := uuid.Parse(c.Param("taskID"))
	if err != nil {
		httpx.WriteError(c, httpx.ErrInvalidInput)
		return
	}
	r, err := h.svc.Get(c.Request.Context(), h.ownerID(c), id)
	if err != nil {
		httpx.WriteError(c, err)
		return
	}
	httpx.OK(c, r)
}

func (h *Handler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("taskID"))
	if err != nil {
		httpx.WriteError(c, httpx.ErrInvalidInput)
		return
	}
	var req UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, httpx.ErrInvalidInput)
		return
	}
	r, err := h.svc.Update(c.Request.Context(), h.ownerID(c), id, req)
	if err != nil {
		httpx.WriteError(c, err)
		return
	}
	httpx.OK(c, r)
}

func (h *Handler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("taskID"))
	if err != nil {
		httpx.WriteError(c, httpx.ErrInvalidInput)
		return
	}
	if err := h.svc.Delete(c.Request.Context(), h.ownerID(c), id); err != nil {
		httpx.WriteError(c, err)
		return
	}
	httpx.NoContent(c)
}

func parseFilter(c *gin.Context) Filter {
	var f Filter
	if s := c.Query("status"); s != "" {
		st := Status(s)
		f.Status = &st
	}
	if p := c.Query("priority"); p != "" {
		pr := Priority(p)
		f.Priority = &pr
	}
	if a := c.Query("assigned_to"); a != "" {
		if id, err := uuid.Parse(a); err == nil {
			f.AssignedTo = &id
		}
	}
	return f
}
```

- [ ] **Step 2: `routes.go`**

Conteúdo:
```go
package task

import "github.com/gin-gonic/gin"

func RegisterRoutes(rg *gin.RouterGroup, h *Handler) {
	rg.GET("/projects/:projectID/tasks", h.List)
	rg.POST("/projects/:projectID/tasks", h.Create)
	rg.GET("/tasks/:taskID", h.Get)
	rg.PATCH("/tasks/:taskID", h.Update)
	rg.DELETE("/tasks/:taskID", h.Delete)
}
```

- [ ] **Step 3: Atualizar `main.go`**

Adicione depois do wiring de project:
```go
	taskRepo := task.NewRepository(db)
	taskSvc := task.NewService(taskRepo, projectRepo)
	taskHandler := task.NewHandler(taskSvc)
	task.RegisterRoutes(authed, taskHandler)
```
E o import `"github.com/dapjw/taskmanager/internal/task"`.

- [ ] **Step 4: Smoke test**

Run: `go run ./cmd/api`. Em outro terminal (com `$TOKEN` e `$PROJECT_ID`):
```bash
PROJECT_ID=$(curl -s -X POST http://localhost:8080/api/v1/projects \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"name":"P"}' | jq -r .data.id)

curl -i -X POST http://localhost:8080/api/v1/projects/$PROJECT_ID/tasks \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"title":"Primeira task","priority":"high"}'

curl -i http://localhost:8080/api/v1/projects/$PROJECT_ID/tasks?status=todo \
  -H "Authorization: Bearer $TOKEN"
```
Expected: 201 e 200.

- [ ] **Step 5: Commit**

```bash
git add internal/task/handler.go internal/task/routes.go cmd/api/main.go
git commit -m "feat(task): handler + routes wired"
```

---

## Phase 6 — Comment feature

### Task 26: Comments migration

**Files:**
- Create: `migrations/0004_create_comments.up.sql`
- Create: `migrations/0004_create_comments.down.sql`

- [ ] **Step 1: Up**

Conteúdo:
```sql
CREATE TABLE comments (
    id         UUID PRIMARY KEY,
    task_id    UUID NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    author_id  UUID NOT NULL REFERENCES users(id),
    body       TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX idx_comments_task_id ON comments(task_id);
CREATE INDEX idx_comments_deleted_at ON comments(deleted_at);
```

- [ ] **Step 2: Down**

Conteúdo:
```sql
DROP TABLE IF EXISTS comments;
```

- [ ] **Step 3: Aplicar**

Run:
```bash
make migrate-up
docker compose exec postgres psql -U taskmanager -d taskmanager -c "\d comments"
```

- [ ] **Step 4: Commit**

```bash
git add migrations/0004_*
git commit -m "feat(migrations): create comments table"
```

---

### Task 27: Comment — model, DTOs, repository

**Files:**
- Create: `internal/comment/model.go`
- Create: `internal/comment/dto.go`
- Create: `internal/comment/repository.go`
- Create: `internal/comment/repository_integration_test.go`

- [ ] **Step 1: `model.go`**

Conteúdo:
```go
package comment

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Comment struct {
	ID        uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	TaskID    uuid.UUID      `gorm:"type:uuid;not null;index" json:"task_id"`
	AuthorID  uuid.UUID      `gorm:"type:uuid;not null" json:"author_id"`
	Body      string         `gorm:"not null" json:"body"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (c *Comment) BeforeCreate(tx *gorm.DB) error {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	return nil
}

func (Comment) TableName() string { return "comments" }
```

- [ ] **Step 2: `dto.go`**

Conteúdo:
```go
package comment

import (
	"time"

	"github.com/google/uuid"
)

type CreateRequest struct {
	Body string `json:"body" binding:"required,min=1,max=2000"`
}

type Response struct {
	ID        uuid.UUID `json:"id"`
	TaskID    uuid.UUID `json:"task_id"`
	AuthorID  uuid.UUID `json:"author_id"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func ToResponse(c *Comment) Response {
	return Response{
		ID: c.ID, TaskID: c.TaskID, AuthorID: c.AuthorID,
		Body: c.Body, CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt,
	}
}
```

- [ ] **Step 3: `repository.go`**

Conteúdo:
```go
package comment

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/dapjw/taskmanager/internal/httpx"
)

type Repository interface {
	Create(ctx context.Context, c *Comment) error
	GetByID(ctx context.Context, id uuid.UUID) (*Comment, error)
	ListByTask(ctx context.Context, taskID uuid.UUID, limit, offset int) ([]Comment, int64, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type gormRepo struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) Repository { return &gormRepo{db: db} }

func (r *gormRepo) Create(ctx context.Context, c *Comment) error {
	return r.db.WithContext(ctx).Create(c).Error
}

func (r *gormRepo) GetByID(ctx context.Context, id uuid.UUID) (*Comment, error) {
	var c Comment
	if err := r.db.WithContext(ctx).First(&c, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, httpx.ErrNotFound
		}
		return nil, err
	}
	return &c, nil
}

func (r *gormRepo) ListByTask(ctx context.Context, taskID uuid.UUID, limit, offset int) ([]Comment, int64, error) {
	q := r.db.WithContext(ctx).Model(&Comment{}).Where("task_id = ?", taskID)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var items []Comment
	if err := q.Order("created_at ASC").Limit(limit).Offset(offset).Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *gormRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&Comment{}, "id = ?", id).Error
}
```

- [ ] **Step 4: Teste de integração**

Conteúdo de `internal/comment/repository_integration_test.go`:
```go
//go:build integration

package comment_test

import (
	"context"
	"testing"

	"github.com/dapjw/taskmanager/internal/comment"
	"github.com/dapjw/taskmanager/internal/project"
	"github.com/dapjw/taskmanager/internal/task"
	"github.com/dapjw/taskmanager/internal/testhelpers"
	"github.com/dapjw/taskmanager/internal/user"
)

func TestCommentRepository_CRUD(t *testing.T) {
	db := testhelpers.NewPostgresDB(t)
	ctx := context.Background()

	u := &user.User{Email: "o@x.com", Password: "h", Name: "O"}
	_ = user.NewRepository(db).Create(ctx, u)
	p := &project.Project{OwnerID: u.ID, Name: "P"}
	_ = project.NewRepository(db).Create(ctx, p)
	tk := &task.Task{ProjectID: p.ID, Title: "T", Status: task.StatusTodo, Priority: task.PriorityMedium}
	_ = task.NewRepository(db).Create(ctx, tk)

	repo := comment.NewRepository(db)
	c := &comment.Comment{TaskID: tk.ID, AuthorID: u.ID, Body: "hi"}
	if err := repo.Create(ctx, c); err != nil {
		t.Fatalf("create: %v", err)
	}
	items, total, err := repo.ListByTask(ctx, tk.ID, 10, 0)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if total != 1 || len(items) != 1 {
		t.Errorf("got %d/%d", len(items), total)
	}
	if err := repo.Delete(ctx, c.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
}
```

- [ ] **Step 5: Rodar**

Run: `go test -tags=integration ./internal/comment/... -v -count=1`
Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add internal/comment/
git commit -m "feat(comment): model, dto, repository"
```

---

### Task 28: Comment service (com ownership via task→project)

**Files:**
- Create: `internal/comment/service.go`
- Create: `internal/comment/service_test.go`

- [ ] **Step 1: Teste**

Conteúdo de `internal/comment/service_test.go`:
```go
package comment

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/dapjw/taskmanager/internal/httpx"
	"github.com/dapjw/taskmanager/internal/project"
	"github.com/dapjw/taskmanager/internal/task"
)

type fakeCommentRepo struct {
	items map[uuid.UUID]*Comment
}

func newFakeCommentRepo() *fakeCommentRepo {
	return &fakeCommentRepo{items: map[uuid.UUID]*Comment{}}
}
func (f *fakeCommentRepo) Create(_ context.Context, c *Comment) error {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	f.items[c.ID] = c
	return nil
}
func (f *fakeCommentRepo) GetByID(_ context.Context, id uuid.UUID) (*Comment, error) {
	if c, ok := f.items[id]; ok {
		return c, nil
	}
	return nil, httpx.ErrNotFound
}
func (f *fakeCommentRepo) ListByTask(_ context.Context, tid uuid.UUID, _, _ int) ([]Comment, int64, error) {
	var out []Comment
	for _, c := range f.items {
		if c.TaskID == tid {
			out = append(out, *c)
		}
	}
	return out, int64(len(out)), nil
}
func (f *fakeCommentRepo) Delete(_ context.Context, id uuid.UUID) error {
	delete(f.items, id)
	return nil
}

type fakeTaskRepo struct {
	items map[uuid.UUID]*task.Task
}

func newFakeTaskRepo() *fakeTaskRepo {
	return &fakeTaskRepo{items: map[uuid.UUID]*task.Task{}}
}
func (f *fakeTaskRepo) Create(_ context.Context, t *task.Task) error {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}
	f.items[t.ID] = t
	return nil
}
func (f *fakeTaskRepo) GetByID(_ context.Context, id uuid.UUID) (*task.Task, error) {
	if t, ok := f.items[id]; ok {
		return t, nil
	}
	return nil, httpx.ErrNotFound
}
func (f *fakeTaskRepo) ListByProject(_ context.Context, _ uuid.UUID, _ task.Filter, _, _ int) ([]task.Task, int64, error) {
	return nil, 0, nil
}
func (f *fakeTaskRepo) Update(_ context.Context, t *task.Task) error {
	f.items[t.ID] = t
	return nil
}
func (f *fakeTaskRepo) Delete(_ context.Context, id uuid.UUID) error {
	delete(f.items, id)
	return nil
}

type fakeProjectRepo struct {
	items map[uuid.UUID]*project.Project
}

func newFakeProjectRepo() *fakeProjectRepo {
	return &fakeProjectRepo{items: map[uuid.UUID]*project.Project{}}
}
func (f *fakeProjectRepo) Create(_ context.Context, p *project.Project) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	f.items[p.ID] = p
	return nil
}
func (f *fakeProjectRepo) GetByID(_ context.Context, id uuid.UUID) (*project.Project, error) {
	if p, ok := f.items[id]; ok {
		return p, nil
	}
	return nil, httpx.ErrNotFound
}
func (f *fakeProjectRepo) ListByOwner(_ context.Context, _ uuid.UUID, _, _ int) ([]project.Project, int64, error) {
	return nil, 0, nil
}
func (f *fakeProjectRepo) Update(_ context.Context, p *project.Project) error {
	f.items[p.ID] = p
	return nil
}
func (f *fakeProjectRepo) Delete(_ context.Context, id uuid.UUID) error {
	delete(f.items, id)
	return nil
}

func setup(t *testing.T) (*Service, uuid.UUID, uuid.UUID) {
	t.Helper()
	owner := uuid.New()
	pid := uuid.New()
	tid := uuid.New()
	pr := newFakeProjectRepo()
	_ = pr.Create(context.Background(), &project.Project{ID: pid, OwnerID: owner, Name: "P"})
	tr := newFakeTaskRepo()
	_ = tr.Create(context.Background(), &task.Task{ID: tid, ProjectID: pid, Title: "T"})
	s := NewService(newFakeCommentRepo(), tr, pr)
	return s, owner, tid
}

func TestCommentService_CreateList(t *testing.T) {
	s, owner, tid := setup(t)
	r, err := s.Create(context.Background(), owner, tid, CreateRequest{Body: "hello"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if r.Body != "hello" {
		t.Errorf("Body = %q", r.Body)
	}
	items, total, err := s.List(context.Background(), owner, tid, 10, 0)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if total != 1 || len(items) != 1 {
		t.Errorf("got %d/%d", len(items), total)
	}
}

func TestCommentService_ForbiddenForNonOwner(t *testing.T) {
	s, _, tid := setup(t)
	_, err := s.Create(context.Background(), uuid.New(), tid, CreateRequest{Body: "x"})
	if !errors.Is(err, httpx.ErrForbidden) {
		t.Errorf("err = %v, want ErrForbidden", err)
	}
}

func TestCommentService_DeleteOnlyByAuthor(t *testing.T) {
	s, owner, tid := setup(t)
	r, _ := s.Create(context.Background(), owner, tid, CreateRequest{Body: "x"})
	// outro usuário (mesmo sendo dono do projeto não é o caso aqui) — usar o próprio owner é autor
	if err := s.Delete(context.Background(), owner, r.ID); err != nil {
		t.Fatalf("Delete by author: %v", err)
	}
}

func TestCommentService_Delete_ForbiddenForNonAuthor(t *testing.T) {
	s, owner, tid := setup(t)
	r, _ := s.Create(context.Background(), owner, tid, CreateRequest{Body: "x"})
	err := s.Delete(context.Background(), uuid.New(), r.ID)
	if !errors.Is(err, httpx.ErrForbidden) {
		t.Errorf("err = %v, want ErrForbidden", err)
	}
}
```

- [ ] **Step 2: Rodar — falha**

Run: `go test ./internal/comment/...`
Expected: erro de compilação.

- [ ] **Step 3: Implementar `service.go`**

Conteúdo:
```go
package comment

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/dapjw/taskmanager/internal/httpx"
	"github.com/dapjw/taskmanager/internal/project"
	"github.com/dapjw/taskmanager/internal/task"
)

type Service struct {
	repo     Repository
	tasks    task.Repository
	projects project.Repository
}

func NewService(repo Repository, tasks task.Repository, projects project.Repository) *Service {
	return &Service{repo: repo, tasks: tasks, projects: projects}
}

func (s *Service) ensureTaskAccess(ctx context.Context, userID, taskID uuid.UUID) (*task.Task, error) {
	t, err := s.tasks.GetByID(ctx, taskID)
	if err != nil {
		return nil, err
	}
	p, err := s.projects.GetByID(ctx, t.ProjectID)
	if err != nil {
		return nil, err
	}
	if p.OwnerID != userID {
		return nil, fmt.Errorf("%w: not project owner", httpx.ErrForbidden)
	}
	return t, nil
}

func (s *Service) Create(ctx context.Context, userID, taskID uuid.UUID, req CreateRequest) (*Response, error) {
	if _, err := s.ensureTaskAccess(ctx, userID, taskID); err != nil {
		return nil, err
	}
	c := &Comment{TaskID: taskID, AuthorID: userID, Body: req.Body}
	if err := s.repo.Create(ctx, c); err != nil {
		return nil, err
	}
	r := ToResponse(c)
	return &r, nil
}

func (s *Service) List(ctx context.Context, userID, taskID uuid.UUID, limit, offset int) ([]Response, int64, error) {
	if _, err := s.ensureTaskAccess(ctx, userID, taskID); err != nil {
		return nil, 0, err
	}
	items, total, err := s.repo.ListByTask(ctx, taskID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	resp := make([]Response, len(items))
	for i := range items {
		resp[i] = ToResponse(&items[i])
	}
	return resp, total, nil
}

func (s *Service) Delete(ctx context.Context, userID, id uuid.UUID) error {
	c, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if c.AuthorID != userID {
		return fmt.Errorf("%w: only the author can delete", httpx.ErrForbidden)
	}
	return s.repo.Delete(ctx, id)
}
```

- [ ] **Step 4: Rodar — passa**

Run: `go test ./internal/comment/... -v`
Expected: PASS para os testes unitários.

- [ ] **Step 5: Commit**

```bash
git add internal/comment/service.go internal/comment/service_test.go
git commit -m "feat(comment): service with task-scoped access and author-only delete"
```

---

### Task 29: Comment handler + routes + wire em main

**Files:**
- Create: `internal/comment/handler.go`
- Create: `internal/comment/routes.go`
- Modify: `cmd/api/main.go`

- [ ] **Step 1: `handler.go`**

Conteúdo:
```go
package comment

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/dapjw/taskmanager/internal/httpx"
	"github.com/dapjw/taskmanager/internal/middleware"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) userID(c *gin.Context) uuid.UUID {
	v, _ := c.Get(middleware.UserIDKey)
	id, _ := v.(uuid.UUID)
	return id
}

func (h *Handler) List(c *gin.Context) {
	tid, err := uuid.Parse(c.Param("taskID"))
	if err != nil {
		httpx.WriteError(c, httpx.ErrInvalidInput)
		return
	}
	p := httpx.ParsePagination(c)
	items, total, err := h.svc.List(c.Request.Context(), h.userID(c), tid, p.Limit, p.Offset())
	if err != nil {
		httpx.WriteError(c, err)
		return
	}
	httpx.List(c, items, httpx.Meta{Page: p.Page, Limit: p.Limit, Total: total})
}

func (h *Handler) Create(c *gin.Context) {
	tid, err := uuid.Parse(c.Param("taskID"))
	if err != nil {
		httpx.WriteError(c, httpx.ErrInvalidInput)
		return
	}
	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, httpx.ErrInvalidInput)
		return
	}
	r, err := h.svc.Create(c.Request.Context(), h.userID(c), tid, req)
	if err != nil {
		httpx.WriteError(c, err)
		return
	}
	httpx.Created(c, r)
}

func (h *Handler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httpx.WriteError(c, httpx.ErrInvalidInput)
		return
	}
	if err := h.svc.Delete(c.Request.Context(), h.userID(c), id); err != nil {
		httpx.WriteError(c, err)
		return
	}
	httpx.NoContent(c)
}
```

- [ ] **Step 2: `routes.go`**

Conteúdo:
```go
package comment

import "github.com/gin-gonic/gin"

func RegisterRoutes(rg *gin.RouterGroup, h *Handler) {
	rg.GET("/tasks/:taskID/comments", h.List)
	rg.POST("/tasks/:taskID/comments", h.Create)
	rg.DELETE("/comments/:id", h.Delete)
}
```

- [ ] **Step 3: Atualizar `main.go`**

Adicione depois do wiring de task:
```go
	commentRepo := comment.NewRepository(db)
	commentSvc := comment.NewService(commentRepo, taskRepo, projectRepo)
	commentHandler := comment.NewHandler(commentSvc)
	comment.RegisterRoutes(authed, commentHandler)
```
E o import `"github.com/dapjw/taskmanager/internal/comment"`.

- [ ] **Step 4: Smoke test**

Run: `go run ./cmd/api`. Em outro terminal, supondo `$TOKEN` e `$TASK_ID`:
```bash
curl -i -X POST http://localhost:8080/api/v1/tasks/$TASK_ID/comments \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"body":"primeiro comentário"}'

curl -i http://localhost:8080/api/v1/tasks/$TASK_ID/comments \
  -H "Authorization: Bearer $TOKEN"
```
Expected: 201 e 200.

- [ ] **Step 5: Commit**

```bash
git add internal/comment/handler.go internal/comment/routes.go cmd/api/main.go
git commit -m "feat(comment): handler + routes wired"
```

---

## Phase 7 — Polish & deploy

### Task 30: Dockerfile multi-stage

**Files:**
- Create: `Dockerfile`
- Modify: `docker-compose.yml`

- [ ] **Step 1: Criar `Dockerfile`**

Conteúdo:
```dockerfile
# syntax=docker/dockerfile:1.7
FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/api ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/api /api
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/api"]
```

- [ ] **Step 2: Adicionar service `api` no `docker-compose.yml`**

Substitua o conteúdo de `docker-compose.yml`:
```yaml
services:
  postgres:
    image: postgres:16-alpine
    environment:
      POSTGRES_USER: taskmanager
      POSTGRES_PASSWORD: taskmanager
      POSTGRES_DB: taskmanager
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U taskmanager"]
      interval: 5s
      timeout: 5s
      retries: 10

  api:
    build: .
    depends_on:
      postgres:
        condition: service_healthy
    environment:
      APP_ENV: production
      PORT: 8080
      DATABASE_URL: postgres://taskmanager:taskmanager@postgres:5432/taskmanager?sslmode=disable
      JWT_SECRET: change-me-please-use-a-32-byte-random-string
      JWT_TTL: 1h
      CORS_ORIGINS: http://localhost:3000
      LOG_LEVEL: info
    ports:
      - "8080:8080"

volumes:
  postgres_data:
```

- [ ] **Step 3: Build e teste**

Run:
```bash
docker compose build api
docker compose up -d
docker compose ps
```
Expected: `api` em estado running.

Run:
```bash
curl -i http://localhost:8080/healthz
```
Expected: `200 OK`.

Nota: migrations precisam rodar contra o Postgres exposto na porta `5432`. Após subir, em outro terminal:
```bash
make migrate-up
```

- [ ] **Step 4: Commit**

```bash
git add Dockerfile docker-compose.yml
git commit -m "chore(deploy): multi-stage dockerfile and api service in compose"
```

---

### Task 31: Linter setup e README final

**Files:**
- Create: `.golangci.yml`
- Modify: `README.md`

- [ ] **Step 1: Criar `.golangci.yml`**

Conteúdo:
```yaml
run:
  timeout: 5m
  tests: true

linters:
  enable:
    - errcheck
    - govet
    - ineffassign
    - staticcheck
    - unused
    - gosec
    - revive
    - gocyclo
    - misspell
  disable-all: false

linters-settings:
  gocyclo:
    min-complexity: 15
  revive:
    rules:
      - name: exported
        disabled: true

issues:
  exclude-rules:
    - path: _test\.go
      linters:
        - gosec
```

- [ ] **Step 2: Rodar linter**

Run:
```bash
golangci-lint run
```
Expected: sem erros (ou apenas warnings cosméticos que você decidirá corrigir).

Caso `golangci-lint` não esteja instalado:
```bash
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
```

- [ ] **Step 3: Atualizar `README.md`**

Substituir conteúdo por:
```markdown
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
```

- [ ] **Step 4: Commit**

```bash
git add .golangci.yml README.md
git commit -m "chore: golangci-lint config and full readme"
```

---

### Task 32: Sanidade final — todos os testes

**Files:** nenhum

- [ ] **Step 1: Rodar todos os testes unitários**

Run: `go test ./... -race -cover`
Expected: PASS em todos os pacotes.

- [ ] **Step 2: Rodar testes de integração**

Run: `docker compose up -d postgres && go test -tags=integration ./... -race -count=1`
Expected: PASS em todos os pacotes que têm testes de integração (user, project, task, comment).

- [ ] **Step 3: Smoke test end-to-end**

Run: `make run`. Em outro terminal:
```bash
# Register
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"email":"e2e@test.com","password":"password1","name":"E2E"}' | jq -r .data.token)

# Create project
PID=$(curl -s -X POST http://localhost:8080/api/v1/projects \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"name":"E2E Project"}' | jq -r .data.id)

# Create task
TID=$(curl -s -X POST http://localhost:8080/api/v1/projects/$PID/tasks \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"title":"E2E task","priority":"high"}' | jq -r .data.id)

# Create comment
curl -s -X POST http://localhost:8080/api/v1/tasks/$TID/comments \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"body":"primeiro comentário"}' | jq .

# List comments
curl -s http://localhost:8080/api/v1/tasks/$TID/comments \
  -H "Authorization: Bearer $TOKEN" | jq .
```
Expected: todos os comandos retornando JSON válido com `data` populado.

- [ ] **Step 4: Commit tag final (opcional)**

```bash
git tag -a v0.1.0 -m "v0.1.0 - first complete release"
```

---

## Self-review summary

- **Spec coverage:** todas as entidades (Users, Projects, Tasks, Comments), endpoints, auth, middleware, validação, error mapping, logging, migrations, testes integração com testcontainers, Docker, graceful shutdown, Makefile, linter e README estão cobertos por tasks.
- **Convenções aplicadas:** TDD em todos os componentes com lógica (services, middleware, httpx, auth); integração via testcontainers para repositories; commits por task.
- **Decisões herdadas da spec:** `AssignedTo` permanece metadata; refresh tokens fora de escopo; AutoMigrate desligado; `internal/` isola pacotes; flat por feature.
