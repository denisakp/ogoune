# Single instance (SQLite)

Ogoune runs on its own, with **no external dependency**: SQLite for storage, an in-process scheduler. Best for a homelab, a small or medium fleet, or an evaluation.

The [Quickstart](/guide/quickstart) gives the `docker run` command. This page covers the other ways.

## Docker Compose

Save this as `compose.yml`, and replace the three values marked "change":

```yaml
services:
  ogoune:
    image: ghcr.io/denisakp/ogoune:v1.0.0-beta.13
    container_name: ogoune
    restart: unless-stopped
    ports:
      - "9596:9596"
    volumes:
      - ogoune_data:/data
    environment:
      SQLITE_PATH: /data/ogoune.db
      APP_SECRET_KEY: ""                # change: openssl rand -hex 32
      AUTH_EMAIL: admin@example.com     # change
      AUTH_PASSWORD: change-me-now      # change

volumes:
  ogoune_data:
```

```bash
docker compose up -d
curl http://localhost:9596/health   # → OK
```

## From source

You need Go 1.25+, Node.js 24 and pnpm.

```bash
git clone https://github.com/denisakp/ogoune.git
cd ogoune
(cd web && pnpm install)
make build        # web/dist + dist/ogoune

export APP_SECRET_KEY=$(openssl rand -hex 32)
export AUTH_EMAIL=admin@example.com AUTH_PASSWORD=change-me-now
./dist/ogoune
```

Run it from the repository root: the server reads the web interface from `web/dist` (`STATIC_DIR`) and writes `ogoune.db` in the current directory (`SQLITE_PATH`). Keep the same `APP_SECRET_KEY` between runs, for example in a `.env` file.

## Back up

See [Upgrading](/self-host/upgrading#before-you-start).
