# Chirpy

A Twitter-style microblogging REST API written in Go. Users can sign up, log in, post short messages ("chirps"), and manage them, with JWT authentication, refresh tokens, and a webhook-driven premium membership.

Built with the Go standard library's `net/http`, PostgreSQL, [sqlc](https://sqlc.dev) for type-safe queries, and [goose](https://github.com/pressly/goose) for migrations. Built while working through the Boot.dev "Learn HTTP Servers in Go" course.

## Why it's interesting

- **Authentication done properly:** passwords hashed with Argon2id, short-lived JWT access tokens, and revocable 60-day refresh tokens stored in the database.
- **Authorization:** users can only edit their own account and delete their own chirps.
- **Webhook security:** the Polka payment webhook is protected by an API key, compared in constant time.
- **Type-safe SQL:** queries live in `.sql` files and sqlc generates the Go code.
- **Tested:** unit tests for password hashing, JWTs, header parsing, and profanity filtering.

## Requirements

- Go 1.22 or newer
- PostgreSQL 15 or newer
- [goose](https://github.com/pressly/goose): `go install github.com/pressly/goose/v3/cmd/goose@latest`
- [sqlc](https://sqlc.dev) (only needed if you change the queries): `go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest`

## Setup

1. Clone the repo:

   ```sh
   git clone https://github.com/Ramadan-Lotfy/chirpy.git
   cd chirpy
   ```

2. Create a database:

   ```sh
   psql -U postgres -c "CREATE DATABASE chirpy;"
   ```

3. Create a `.env` file in the project root:

   ```sh
   DB_URL="postgres://postgres:postgres@localhost:5432/chirpy?sslmode=disable"
   PLATFORM="dev"
   JWT_SECRET="<output of: openssl rand -base64 64>"
   POLKA_KEY="<your Polka API key>"
   ```

4. Run the migrations:

   ```sh
   cd sql/schema
   goose postgres "postgres://postgres:postgres@localhost:5432/chirpy" up
   cd ../..
   ```

5. Build and run:

   ```sh
   go build -o out && ./out
   ```

The server listens on `http://localhost:8080`.

## API

### Users and auth

| Method | Path | Auth | Description |
| --- | --- | --- | --- |
| POST | `/api/users` | none | Create a user (`email`, `password`) |
| PUT | `/api/users` | Bearer access token | Update your email and password |
| POST | `/api/login` | none | Returns the user, an access token, and a refresh token |
| POST | `/api/refresh` | Bearer refresh token | Returns a new access token |
| POST | `/api/revoke` | Bearer refresh token | Revokes a refresh token |

### Chirps

| Method | Path | Auth | Description |
| --- | --- | --- | --- |
| POST | `/api/chirps` | Bearer access token | Create a chirp (max 140 characters) |
| GET | `/api/chirps` | none | List chirps |
| GET | `/api/chirps/{chirpID}` | none | Get one chirp |
| DELETE | `/api/chirps/{chirpID}` | Bearer access token | Delete your own chirp |

`GET /api/chirps` accepts two optional query parameters:

- `author_id`: only return chirps by this user
- `sort`: `asc` (default) or `desc`, by creation time

### Other

| Method | Path | Auth | Description |
| --- | --- | --- | --- |
| POST | `/api/polka/webhooks` | `ApiKey` header | Payment webhook that upgrades a user to Chirpy Red |
| GET | `/api/healthz` | none | Readiness check |
| GET | `/admin/metrics` | none | Page view count for the app |
| POST | `/admin/reset` | `PLATFORM=dev` only | Deletes all users (development only) |

### Example

```sh
# Create a user
curl -X POST http://localhost:8080/api/users \
  -d '{"email": "lane@example.com", "password": "04234"}'

# Log in and copy the token
curl -X POST http://localhost:8080/api/login \
  -d '{"email": "lane@example.com", "password": "04234"}'

# Post a chirp
curl -X POST http://localhost:8080/api/chirps \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN" \
  -d '{"body": "Hello, Chirpy!"}'

# List chirps, newest first
curl "http://localhost:8080/api/chirps?sort=desc"
```

## Project structure

```text
.
├── main.go                # config, routes, server
├── handler_*.go           # HTTP handlers by resource
├── json.go                # JSON response helpers
├── profanity.go           # profanity filter
├── internal/
│   ├── auth/              # password hashing, JWTs, token parsing
│   └── database/          # sqlc-generated code (do not edit)
└── sql/
    ├── schema/            # goose migrations
    └── queries/           # sqlc queries
```

## Development

```sh
go test ./...          # run unit tests
sqlc generate          # regenerate code after editing sql/queries
```

## License

MIT