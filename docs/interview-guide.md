# Vegham — Architecture, Security & Demo Guide

## 1. System Architecture
```text
Flutter Mobile App (Owner) ──┐
                             ├──► Go API (:8080, /api/v1) ──► PostgreSQL 17
Next.js Admin (:3001) ───────┘         ▲
  └─ Same-origin /api/bff/*            │
     (HttpOnly cookies, CSRF) ─────────┘
```
- **Go API (`services/api`)**: Single source of truth for business logic, PostgreSQL queries, Argon2id password hashing, JWT/refresh rotation, RBAC, and image re-encoding.
- **Next.js Admin (`apps/admin`)**: React/Tailwind UI + same-origin BFF (`/api/bff/*`) that keeps JWT/refresh tokens in `HttpOnly`, `SameSite=Lax` cookies—never in `localStorage`.

## 2. Security Highlights
- **Authentication**: Argon2id password hashing, HS256 JWT (10m TTL) + 256-bit opaque refresh tokens (SHA-256 hashed in `sessions`) with atomic rotation and reuse detection.
- **RBAC**: Every protected route checks DB user `enabled`, `role` (`admin` vs `owner`), and `must_change_password`. Owners cannot access `/admin/*` (`403`).
- **Concurrency**: Optimistic locking via `version` on shop updates/approvals/activations (`409 Conflict` on stale writes) and `FOR UPDATE` row locks.
- **Media**: JPEG/PNG/WebP only, max 5 MB, decoded and re-encoded in Go to strip EXIF metadata, stored outside webroot.

## 3. Category Hierarchy
- **Main Categories** (`kind = 'shop'`): e.g., `Grocery`, `Bakery`, `Pharmacy`, `Supermarket / Hypermarket`.
- **Subcategories** (`kind = 'product'`, `parent_id`): Scoped to a Main Category (e.g., `Fruits`, `Vegetables`, `Milk` under `Grocery`).
- **Supermarket / Hypermarket**: Uses `allow_all_subcategories = TRUE` so `GET /catalog?kind=product&parent_id=<id>` returns all subcategories automatically.

## 4. 3–5 Minute Demo Script
1. **Mobile**: Register a new shop (photo + GPS/map), show `pending` status blocking product creation.
2. **Admin Dashboard** (`http://127.0.0.1:3001`): Sign in (`admin@vegham.com` / `Pass@1234`), show 5 live metric cards polling every 5s.
3. **Admin Shops**: Filter by category/zone/status, open the pending shop, **Approve** it, and watch Dashboard counts update.
4. **Admin Categories & Zones**: Show Main Categories, Subcategories, `Supermarket / Hypermarket` (`All Subcategories`), and Delivery Zones.
5. **Product CRUD**: Add/edit/toggle availability of a product, and show INR paise formatting.
