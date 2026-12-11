# Shop Starter

A small ecommerce starter with a Go REST API, PostgreSQL product storage,
Redis response caching, and a React + TypeScript storefront.

## Requirements

- Go 1.22 or newer
- Docker Compose (for PostgreSQL and Redis)
- Node.js 20 or newer with npm (for the frontend)

## Run the database and cache

From the project root:

```sh
docker compose up -d
```

PostgreSQL creates the product and backoffice tables and inserts sample records
on its first startup. If the database volume already existed before the
backoffice migration was added, apply it once:

```powershell
Get-Content -Raw .\backend\migrations\002_create_users_carts_favorites.sql | docker exec -i dolphinmischief-postgres-1 psql -v ON_ERROR_STOP=1 -U shop -d shop
```

## Run the API

```sh
cd backend
go mod tidy
go run ./cmd/api
```

Set a private token of at least 32 characters before starting the API:

```powershell
$env:BACKOFFICE_TOKEN = "replace-this-with-your-own-long-random-token"
go run ./cmd/api
```

The API listens on `http://localhost:8080`.

## Run the storefront

```sh
cd frontend
npm install
npm run dev
```

Open `http://localhost:5173`. Vite proxies `/api` requests to the Go API.
If running Vite in a container, set `VITE_API_PROXY_TARGET` to the host API
address (for example, `http://host.docker.internal:8080`).

## Backoffice

Open `http://localhost:5173/backoffice` and enter the same
`BACKOFFICE_TOKEN` used by the API. The staff screen shows user accounts,
cart contents, favorites, and account status. Staff can ban/unban accounts or
permanently delete them. The seeded demo records include active and banned
users; the token is required for every backoffice API request and is kept only
in the page's memory. Customer sign-up/authentication is not implemented yet,
so bans currently update account status but do not block storefront sign-in.

## API

- `GET /healthz` — checks API availability.
- `GET /api/products` — lists products (cached in Redis for two minutes).
- `GET /api/products/{id}` — gets a product by ID (cached in Redis for two
  minutes).
- `POST /api/products` — creates a product and invalidates the product-list
  cache. Send JSON with `name`, `slug`, `description`, `price_cents`, and
  optionally `image_url`.

Example:

```sh
curl -X POST http://localhost:8080/api/products \
  -H "Content-Type: application/json" \
  -d '{"name":"Canvas Tote","slug":"canvas-tote","description":"Everyday carry.","price_cents":2400}'
```

## Configuration

| Variable | Default | Description |
| --- | --- | --- |
| `HTTP_ADDR` | `:8080` | API listen address |
| `DATABASE_URL` | `postgres://shop:shop@localhost:5432/shop?sslmode=disable` | PostgreSQL connection |
| `REDIS_ADDR` | `localhost:6379` | Redis address |
| `REDIS_PASSWORD` | empty | Redis password |
| `REDIS_DB` | `0` | Redis database number |
| `CORS_ORIGIN` | `http://localhost:5173` | Allowed storefront origin |
| `BACKOFFICE_TOKEN` | required (32+ characters) | Protects admin user-management endpoints |
