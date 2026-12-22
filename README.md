# Vegham — Backend, PostgreSQL, API & Admin Console

## Architecture
- **Contract**: [contracts/openapi.yaml](contracts/openapi.yaml) (OpenAPI 3.1, `/api/v1` base, snake_case DTOs)
- **Backend**: `services/api` (Go, Chi, pgx/v5, Argon2id, HS256 JWT + opaque rotating refresh tokens, PostgreSQL 17)
- **Admin Panel**: `apps/admin` (Next.js 15 App Router, TypeScript strict, Tailwind CSS, TanStack Query, Zod, same-origin `/api/bff` with HttpOnly cookies)
- **Infrastructure**: `infra/compose.yaml`, `.env.example`, `Makefile`

## Quick Start (Docker Compose)
```bash
make setup
make up
make seed
make smoke
```
- Admin Console: `http://localhost:3000`
- Go API: `http://localhost:8080/api/v1`
- Health / Readiness: `http://localhost:8080/healthz`, `http://localhost:8080/readyz`

## Demo Credentials (seeded by `make seed`)
- Admin: `admin@example.test` / `VeghamAdmin!2026` (or `DEMO_ADMIN_PASSWORD` in `.env`)
- Owner (Approved & Active): `active@example.test` / `VeghamOwner!2026`
- Owner (Pending): `pending@example.test` / `VeghamOwner!2026`
- Owner (Rejected): `rejected@example.test` / `VeghamOwner!2026`
- Owner (Inactive): `inactive@example.test` / `VeghamOwner!2026`

## Local Native Verification
- Go API: `cd services/api && go vet ./... && go test ./...`
- Next.js Admin: `cd apps/admin && npm run typecheck && npm test && npm run build`
