# Task Manager API

REST API em Go para gerenciamento de tarefas. Stack: Gin + GORM + Postgres + JWT.

## Quickstart

```bash
cp .env.example .env
docker compose up -d postgres
make migrate-up
make run
```

Veja `docs/superpowers/specs/` e `docs/superpowers/plans/` para detalhes.
