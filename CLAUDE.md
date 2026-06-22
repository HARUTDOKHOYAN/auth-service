# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this service is

`aircase-auth-service` is the authentication microservice for AirCase. It owns the
`users` collection in MongoDB (`aircase_auth` DB) and is the **sole holder of the
JWT signing secret** (`JWT_SECRET`). It runs on port `8081`. Module path:
`github.com/aircase/auth-service`.

It does three things: register users (bcrypt-hashed passwords), issue HS256 JWTs on
login, and **introspect tokens** for sibling services. `api-service` cannot validate
JWTs itself — it calls `POST /api/v1/auth/introspect` here because the secret never
leaves this service.

## Commands

```bash
# Run locally (needs a .env with JWT_SECRET set, and a reachable MongoDB)
go run ./cmd/server

go build ./cmd/server          # compile
go vet ./...                   # vet
go test ./...                  # tests (none exist yet)
go test -run TestName ./internal/service   # single test once tests are added

# Regenerate Swagger docs after editing any handler @-annotation or main.go's @title block.
# Required: docs/ is a generated, checked-in package imported by main.go.
swag init -g cmd/server/main.go -o docs --parseInternal --parseDependency
```

There is no `.env.example` checked in despite the README mentioning one. `JWT_SECRET`
has **no default** and `config.Load()` calls `log.Fatal` if it is unset. Other env vars
have defaults: `PORT=8081`, `APP_ENV=development`, `MONGO_URI=mongodb://localhost:27017`,
`MONGO_DB=aircase_auth`, `JWT_TTL=24h`.

## Architecture

Strict one-directional layering wired up in `cmd/server/main.go`:

```
router → handler → service → repository → MongoDB
```

- **`internal/repository`** (`user.go`) — Mongo data access over the `users`
  collection. Ensures the unique `email` index on startup. Translates driver errors
  into domain sentinels: `ErrNotFound`, `ErrDuplicateEmail`.
- **`internal/service`** (`auth.go`) — all business logic: bcrypt hashing, JWT
  signing/parsing, credential checks. Depends on the repository through a narrow
  `userRepo` interface defined in the service package (consumer-defined interface),
  not on the concrete type. Owns sentinels `ErrEmailTaken`, `ErrInvalidCredentials`
  (login errors are deliberately generic so callers can't distinguish bad-email from
  bad-password).
- **`internal/handler`** — Gin HTTP handlers. Map service sentinels to status codes
  (`ErrEmailTaken`→409, `ErrInvalidCredentials`→401, validation→400). Carry the
  Swagger `@`-annotations.
- **`internal/router`** (`router.go`) — route registration only.

`main.go` also handles graceful shutdown (SIGINT/SIGTERM) and MongoDB connect/ping.

### Key conventions

- **Email normalization**: the service lowercases and trims email on both register
  and login. Always go through the service for this — don't query the repo with a
  raw email.
- **JWT identity**: `user_id` claim = the hex-encoded Mongo ObjectID. Tokens are
  HS256. `Login` returns the token already prefixed with `"Bearer "`.
- **Introspection is fail-soft**: any missing/malformed/expired/bad-signature token
  returns `{"active": false}` with HTTP 200 — never an error. `api-service` treats
  "not active" as unauthorized.

## The duplicated identity contract — handle with care

`internal/authclaims/claims.go` defines the wire contract (`UserIDClaim`,
`IntrospectRequest`, `IntrospectResponse`) shared with `aircase-api-service`.

**There is no shared module.** This file is copied **byte-for-byte** into both repos.
Any edit here is a breaking change to both services and must be mirrored in
`aircase-api-service`'s copy. Do not change field names, JSON tags, or the
`user_id` constant without coordinating the other repo.
