# Vegham Backend Handoff

## Base URLs
- **Host**: `http://localhost:8080/api/v1`
- **Docker internal**: `http://api:8080/api/v1`
- **Health / Readiness**: `GET /healthz`, `GET /readyz`
- **OpenAPI Contract**: `contracts/openapi.yaml` (served at `/openapi.yaml` in non-production)

## Startup Commands
```bash
make setup
make up
make seed
make smoke
```

## Architecture
- `services/api/cmd/api`: HTTP server (`chi`), graceful SIGTERM shutdown, bounded DB pool.
- `services/api/cmd/migrate`: Runs SQL migrations in `db/migrations/` and configures least-privilege `vegham_app` role.
- `services/api/cmd/seed`: Idempotent demo data seeder (`admin@example.test`, `active@example.test`, `pending@example.test`, `rejected@example.test`, `inactive@example.test`, `active2@example.test`).
- `services/api/internal/{auth,catalog,dashboard,media,products,shops}`: Feature modules.
- `services/api/internal/platform/{config,db,http,security,storage}`: Config, pgxpool, strict JSON responses, Argon2id, HS256 JWT + rotating opaque refresh tokens, rate limiter, and image decode/re-encode storage.

## Known Limitations
- Rate limiting and single-flight refresh coordination are in-memory per process; multi-instance deployments require Redis.
- Docker is not installed in the generation environment, so live container smoke tests must be run on a host with Docker Desktop.
