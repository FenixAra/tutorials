# Building a web service in golang with Gin and GORM

Code for the fenixara.com tutorial: https://fenixara.com/building-modern-web-services-with-golang-gin-and-gorm-a-practical-guide/

# shop: a small Gin + GORM service on SQLite

Used by two posts (playlist parts 9 and 10):
- Building web services in golang with Gin and GORM
- Organising a Gin and GORM service: a folder structure that grows

Go 1.27.3, Gin v1.12.0, GORM v1.31.2, github.com/glebarez/sqlite v1.11.0 (pure Go SQLite, no cgo, no server).

## Layout

```text
cmd/api/main.go            wires the layers and starts the server
internal/config            ADDR and DB_PATH from the environment
internal/models            GORM models (Product)
internal/database          Open + AutoMigrate
internal/daos              GORM queries (ProductDAO)
internal/services          business rules (trim name, unique name), ProductStore interface
internal/dtos              JSON request/response shapes
internal/handlers          Gin handlers, error -> status code
internal/middleware        RequestID
internal/routes            builds the gin.Engine with all routes
scripts/start.sh, stop.sh  start/stop in the background on a fresh demo.db (for the video)
```

## Env vars

| var     | default   |
|---------|-----------|
| ADDR    | `:8080`   |
| DB_PATH | `shop.db` |

## Endpoints

```text
GET    /healthz
GET    /products
POST   /products        {"name": "Masala chai", "price_paise": 4900}
GET    /products/:id
PUT    /products/:id    {"name": "...", "price_paise": ...}
DELETE /products/:id    204, soft delete (deleted_at is set)
```

## Commands

```bash
go run ./cmd/api                     # terminal 1
curl -s localhost:8080/products      # terminal 2
curl -s -X POST localhost:8080/products -H 'Content-Type: application/json' \
  -d '{"name":"Masala chai","price_paise":4900}'
sqlite3 shop.db 'select id, name, deleted_at from products'
go test ./...
gofmt -l . && go vet ./...
```
