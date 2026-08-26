# product-service

REST API for product create/patch. Clean architecture-ish, layers separated,
DI in main.go. Nothing fancy.

## Structure

```
cmd/server/main.go       wires everything up
domain/                  Product struct + Validate()
service/                 business logic, calls repo
repository/postgres/     talks to postgres
handler/                 http handlers
docs/                    swagger, gen'd by swag init
migrations/              sql files
```

Handler doesn't touch SQL, repo doesn't touch HTTP, domain doesn't import
anything. Makes testing each layer separately easier (fakes instead of real DB/HTTP).

## PATCH

Reads body as `map[string]interface{}` instead of a struct so we know which
keys were actually sent (vs sent as null). `service.PatchProduct()` merges
only the sent fields into the existing product, validates, then does a plain
`UPDATE`.

## Config

`config/config.yml`:
```yaml
port: "8080"
postgres:
  dsn: "postgres://postgres:postgres@localhost:5432/productdb?sslmode=disable"
```

Path is relative, so run stuff from the project root or it won't find the file.

`config.docker.yml` is the same thing but dsn points at `db` instead of
`localhost` — gets mounted in when running via docker-compose.

## Run it

Docker:
```bash
docker compose up --build
```
http://localhost:8080, swagger at /api-docs/index.html

Locally:
```bash
docker compose up -d db
go run ./cmd/server
```

Need to create the table first:
```bash
psql "postgres://postgres:postgres@localhost:5432/productdb?sslmode=disable" -f migrations/001_create_products.up.sql
```

Regen swagger:
```bash
make swagger
```

## API

POST /product
```json
{ "name": "Coffee", "description": "roasted", "price": 100, "sale_price": 80 }
```
```json
{ "successful": true, "error_code": "", "data": { "data1": "...", "data2": "..." } }
```

PATCH /product/{id} — only send fields you want to change
```json
{ "name": "New name" }
```
```json
{ "successful": true, "error_code": "" }
```

## Tests

```bash
go test ./domain/...      # pure Validate() tests, no mocks
go test ./service/...     # orchestrator w/ fake repo
go test ./handler/...     # e2e, real http, fake repo
go test -tags=integration ./repository/postgres/...  # needs real postgres
```

Integration test needs `POSTGRES_TEST_DSN` set or it just skips:
```bash
export POSTGRES_TEST_DSN="postgres://postgres:postgres@localhost:5432/productdb?sslmode=disable"
```

`make test` runs the first 3, `make test-integration` runs the last one.