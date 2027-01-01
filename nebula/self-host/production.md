# PostgreSQL + Redis

For a larger fleet, or if you already operate PostgreSQL: data goes to **PostgreSQL**, and checks are queued in **Redis** (Asynq). The same container serves the web interface and runs the checks; there is no separate worker to deploy.

## Start it

```bash
git clone https://github.com/denisakp/ogoune.git
cd ogoune
cp .env.example .env
```

Set these in `.env`:

```env
COMPOSE_PROFILES=full
DB_DRIVER=postgres
DATABASE_URL=postgres://ogoune:ogoune@postgres:5432/ogoune?sslmode=disable
SCHEDULER_MODE=asynq
REDIS_URL=redis:6379

# required: two different outputs of `openssl rand -hex 32`
APP_SECRET_KEY=
JWT_SECRET=
# your admin login
AUTH_EMAIL=
AUTH_PASSWORD=
```

`REDIS_URL` is a plain `host:port`. Do not add a `redis://` prefix.

```bash
docker compose up -d
docker compose ps
curl http://localhost:9596/health   # → OK
```

On the first start the server may log a few connection errors and restart while PostgreSQL gets ready.

Without `COMPOSE_PROFILES=full` and the four lines under it, the same file starts Ogoune alone on SQLite.

## TLS

Ogoune serves plain HTTP. Put your own reverse proxy in front of it.

## Back up

```bash
docker compose exec -T postgres pg_dump -U ogoune ogoune > backup.sql
```

Keep `APP_SECRET_KEY` with your backups: without it the stored credentials cannot be read.

See [Configuration](/self-host/configuration) for every variable.
