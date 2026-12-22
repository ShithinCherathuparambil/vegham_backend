# Vegham Admin Panel Handoff

## Local URL
- `http://localhost:3000` (proxies API calls through same-origin `/api/bff/*` to `API_BASE_URL`)

## Startup Commands
```bash
cd apps/admin
npm install
npm run typecheck
npm test
npm run build
npm start
```

## Routes
- `/login`: Admin-only sign-in (owner accounts rejected with 403).
- `/change-password`: Forced temporary password change when `must_change_password` is true.
- `/dashboard`: 5 live metric cards polling every 5 seconds while visible.
- `/shops`: Search, category, Zone 1–6, approval status, active filters, pagination, and Create Shop modal.
- `/shops/[id]`: Shop details, optimistic-locked edit (`version`), approve/reject with reason, activate/deactivate, and read-only products tab with INR paise formatting.

## Security
- Tokens are stored only in `HttpOnly`, `SameSite=Lax` cookies (`vegham_at`, `vegham_rt`) set by `/api/bff`.
- Explicit route and UUID allowlist in `apps/admin/src/server/security/bff.ts`; origin verification on mutations.
- Single-flight refresh per session in-memory (single-process constraint).
