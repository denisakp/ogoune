# Quickstart

Run Ogoune with zero external dependencies.

## With Docker

Choose your own email and password in the first block (avoid `$` in the password), then run both:

```bash
cat > ogoune.env <<EOF
APP_SECRET_KEY=$(openssl rand -hex 32)
AUTH_EMAIL=admin@example.com
AUTH_PASSWORD=change-me-now
SQLITE_PATH=/data/ogoune.db
EOF

docker run -d \
  --name ogoune \
  --restart unless-stopped \
  -p 9596:9596 \
  -v ogoune_data:/data \
  --env-file ogoune.env \
  ghcr.io/denisakp/ogoune:v1.0.0-beta.12
```

Open `http://localhost:9596` and log in with that email and password. Keep `ogoune.env`: it holds the key that encrypts your stored credentials. If you lose it, they cannot be recovered.

## From source

### Prerequisites

- Go 1.24+
- A secret key: `openssl rand -hex 32`

### Run

```bash
cp .env.example .env          # set APP_SECRET_KEY
DB_DRIVER=sqlite \
  SQLITE_PATH=./ogoune.db \
  SCHEDULER_MODE=timingwheel \
  go run ./cmd/api
```

::: warning
`APP_SECRET_KEY` is mandatory — the app refuses to start without it.
:::

## Full stack (production-like)

```bash
docker compose up -d          # Postgres + Redis
go run ./cmd/api
```

## Frontend dev

```bash
cd web && pnpm install && pnpm dev   # http://localhost:5173
```

Next: [Core concepts](/guide/concepts).
