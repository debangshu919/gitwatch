# GitWatch

GitWatch watches GitHub repositories and delivers issue and pull-request notifications.

This repository is the Go microservices rewrite. Application behavior is not implemented yet; the tree is bootstrapped so services, infrastructure, and docs can land on a production-shaped layout.

## Architecture

| Process | Path | Role |
| --- | --- | --- |
| `api` | `services/api` | HTTP API |
| `poller` | `services/poller` | GitHub polling worker |
| `notifier` | `services/notifier` | Notification worker |
| `auth` | `apps/auth` | Authentication service |
| `web` | `apps/web` | Dashboard |
| Postgres | `deploy/compose.yml` | Primary datastore |
| Kafka | `deploy/compose.yml` | `github.events` and `notifications.dlq` |

Shared Go code lives in `internal/`. Deployment files live in `deploy/`.

Current service binaries only load config, emit logs, and serve `/healthz` plus `/readyz`.

## Requirements

- Go 1.26+
- Bun 1.4+
- Docker Compose
- Make, plus Git Bash on Windows

## Quick start

```bash
cp .env.example .env
make install
make dev-infra
```

In separate terminals:

```bash
make dev-api
make dev-poller
make dev-notifier
make dev-auth
make dev-web
```

Health checks:

- API: http://localhost:8080/healthz
- Auth: http://localhost:3001/healthz
- Web: http://localhost:3000/healthz

Full stack in Docker:

```bash
make up
```

Production overlay, which refuses placeholder secrets:

```bash
make up-prod
```

## Make targets

```bash
make help
```

## Documentation

- [Development](docs/development.md)
- [Configuration](docs/configuration.md)
- [Architecture](docs/architecture.md)
- [Production](docs/production.md)

## License

[GNU Affero General Public License v3.0](LICENSE)
