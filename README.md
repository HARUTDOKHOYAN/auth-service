# aircase-auth-service

Authentication microservice for AirCase. Owns the `users` collection and is the
**only** holder of the JWT signing secret.

- **Module:** `github.com/aircase/auth-service`
- **Port:** `8081`
- **Database:** `aircase_auth`

## Responsibilities

- Register / login (bcrypt password hashing).
- Issue HS256 JWTs (`user_id` = hex Mongo ObjectID).
- **Token introspection** for other services (`api-service`) — the signing
  secret never leaves this service.

## Endpoints

| Method | Path | Auth | Purpose |
|---|---|---|---|
| POST | `/api/v1/auth/register` | public | create account |
| POST | `/api/v1/auth/login` | public | returns `{"token": "Bearer <jwt>"}` |
| POST | `/api/v1/auth/introspect` | service | validate a token, return `{active, user_id, exp}` |
| GET | `/health` | public | liveness |
| GET | `/swagger/index.html` | public | API docs |

## The identity contract (DUPLICATED — keep in sync with api-service)

`internal/authclaims/claims.go` defines the wire contract shared with
`aircase-api-service`. There is **no shared module**: the file is copied
byte-for-byte into both repos. Any change is a breaking change to both.

```jsonc
// POST /api/v1/auth/introspect
// request:
{ "token": "<jwt>" }            // or send it as an Authorization: Bearer header
// response (200):
{ "active": true, "user_id": "<hex ObjectID>", "exp": 1719090000 }
{ "active": false }             // expired / malformed / bad signature
```

## Run locally

```bash
cp .env.example .env   # set JWT_SECRET
go run ./cmd/server
```

Regenerate Swagger after changing handler annotations:

```bash
swag init -g cmd/server/main.go -o docs --parseInternal --parseDependency
```
