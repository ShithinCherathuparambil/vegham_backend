package auth

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	httpx "vegham/api/internal/platform/http"
	"vegham/api/internal/platform/security"
)

type contextKey string

const (
	ctxUserID             contextKey = "user_id"
	ctxRole               contextKey = "role"
	ctxMustChangePassword contextKey = "must_change_password"
)

type AuthContext struct {
	UserID             uuid.UUID
	Role               string
	MustChangePassword bool
}

func FromContext(ctx context.Context) (AuthContext, bool) {
	uid, ok := ctx.Value(ctxUserID).(uuid.UUID)
	if !ok {
		return AuthContext{}, false
	}
	role, _ := ctx.Value(ctxRole).(string)
	mcp, _ := ctx.Value(ctxMustChangePassword).(bool)
	return AuthContext{
		UserID:             uid,
		Role:               role,
		MustChangePassword: mcp,
	}, true
}

func RequireAuth(jwtMgr *security.JWTManager, pool *pgxpool.Pool, allowMustChange bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if !strings.HasPrefix(authHeader, "Bearer ") {
				httpx.Error(w, r, http.StatusUnauthorized, "unauthorized", "missing or invalid authorization header", nil)
				return
			}
			tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
			claims, err := jwtMgr.VerifyAccessToken(tokenStr)
			if err != nil {
				httpx.Error(w, r, http.StatusUnauthorized, "unauthorized", "invalid or expired token", nil)
				return
			}
			uid, err := uuid.Parse(claims.UserID)
			if err != nil {
				httpx.Error(w, r, http.StatusUnauthorized, "unauthorized", "invalid subject", nil)
				return
			}

			var role string
			var enabled, mustChange bool
			err = pool.QueryRow(r.Context(),
				`SELECT role, enabled, must_change_password FROM users WHERE id = $1`, uid,
			).Scan(&role, &enabled, &mustChange)
			if err != nil || !enabled {
				httpx.Error(w, r, http.StatusUnauthorized, "unauthorized", "account disabled or not found", nil)
				return
			}

			if mustChange && !allowMustChange {
				httpx.Error(w, r, http.StatusForbidden, "password_change_required", "must change temporary password before accessing this resource", nil)
				return
			}

			ctx := context.WithValue(r.Context(), ctxUserID, uid)
			ctx = context.WithValue(ctx, ctxRole, role)
			ctx = context.WithValue(ctx, ctxMustChangePassword, mustChange)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func RequireRole(allowedRoles ...string) func(http.Handler) http.Handler {
	allowed := make(map[string]bool, len(allowedRoles))
	for _, r := range allowedRoles {
		allowed[r] = true
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ac, ok := FromContext(r.Context())
			if !ok || !allowed[ac.Role] {
				httpx.Error(w, r, http.StatusForbidden, "forbidden", "insufficient permissions", nil)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
