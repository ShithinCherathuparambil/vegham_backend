package auth

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	httpx "vegham/api/internal/platform/http"
	"vegham/api/internal/platform/security"
	"vegham/api/internal/platform/storage"
)

type Handler struct {
	pool       *pgxpool.Pool
	jwtMgr     *security.JWTManager
	storage    *storage.LocalStorage
	limiter    *security.RateLimiter
	refreshTTL time.Duration
	maxUpload  int64
}

func NewHandler(pool *pgxpool.Pool, jwtMgr *security.JWTManager, st *storage.LocalStorage, limiter *security.RateLimiter, refreshTTL time.Duration, maxUpload int64) *Handler {
	return &Handler{
		pool:       pool,
		jwtMgr:     jwtMgr,
		storage:    st,
		limiter:    limiter,
		refreshTTL: refreshTTL,
		maxUpload:  maxUpload,
	}
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

type registerRequest struct {
	OwnerName          string  `json:"owner_name"`
	ShopName           string  `json:"shop_name"`
	Mobile             string  `json:"mobile"`
	Email              string  `json:"email"`
	Password           string  `json:"password"`
	CategoryID         string  `json:"category_id"`
	Address            string  `json:"address"`
	Zone               int     `json:"zone"`
	PhotoID            string  `json:"photo_id"`
	RegistrationTicket string  `json:"registration_ticket"`
	Latitude           float64 `json:"latitude"`
	Longitude          float64 `json:"longitude"`
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	if !h.limiter.Allow("login:" + r.RemoteAddr) {
		httpx.Error(w, r, http.StatusTooManyRequests, "rate_limited", "too many login attempts", nil)
		return
	}
	var req loginRequest
	if err := httpx.DecodeStrictJSON(r, &req, 4096); err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "bad_request", "invalid JSON payload", nil)
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if email == "" || req.Password == "" {
		httpx.Error(w, r, http.StatusUnprocessableEntity, "validation_error", "email and password are required", nil)
		return
	}

	var id uuid.UUID
	var role, hash, name, dbEmail string
	var enabled, mustChange bool
	err := h.pool.QueryRow(r.Context(),
		`SELECT id, role, password_hash, name, email, enabled, must_change_password
		 FROM users WHERE LOWER(TRIM(email)) = $1`, email,
	).Scan(&id, &role, &hash, &name, &dbEmail, &enabled, &mustChange)
	if err != nil {
		httpx.Error(w, r, http.StatusUnauthorized, "invalid_credentials", "invalid email or password", nil)
		return
	}

	ok, err := security.VerifyPassword(req.Password, hash)
	if err != nil || !ok || !enabled {
		httpx.Error(w, r, http.StatusUnauthorized, "invalid_credentials", "invalid email or password", nil)
		return
	}

	accessToken, expiresIn, err := h.jwtMgr.IssueAccessToken(id, role)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "failed to issue token", nil)
		return
	}
	rawRefresh, hashRefresh, err := security.GenerateOpaqueToken()
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "failed to issue refresh token", nil)
		return
	}

	familyID := uuid.New()
	_, err = h.pool.Exec(r.Context(),
		`INSERT INTO sessions (token_hash, family_id, user_id, expires_at) VALUES ($1, $2, $3, $4)`,
		hashRefresh, familyID, id, time.Now().UTC().Add(h.refreshTTL),
	)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "failed to create session", nil)
		return
	}

	httpx.JSON(w, http.StatusOK, map[string]any{
		"access_token":  accessToken,
		"refresh_token": rawRefresh,
		"expires_in":    expiresIn,
		"user": map[string]any{
			"id":                   id,
			"role":                 role,
			"must_change_password": mustChange,
			"name":                 name,
			"email":                dbEmail,
		},
	})
}

func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	if !h.limiter.Allow("refresh:" + r.RemoteAddr) {
		httpx.Error(w, r, http.StatusTooManyRequests, "rate_limited", "too many refresh attempts", nil)
		return
	}
	var req refreshRequest
	if err := httpx.DecodeStrictJSON(r, &req, 4096); err != nil || req.RefreshToken == "" {
		httpx.Error(w, r, http.StatusBadRequest, "bad_request", "invalid refresh token payload", nil)
		return
	}
	tokenHash := security.HashOpaqueToken(req.RefreshToken)

	tx, err := h.pool.Begin(r.Context())
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "database error", nil)
		return
	}
	defer tx.Rollback(r.Context())

	var sessID, familyID, userID uuid.UUID
	var expiresAt time.Time
	var revokedAt, replacedBy *time.Time
	var replacedByID *uuid.UUID
	err = tx.QueryRow(r.Context(),
		`SELECT id, family_id, user_id, expires_at, revoked_at, replaced_by
		 FROM sessions WHERE token_hash = $1 FOR UPDATE`, tokenHash,
	).Scan(&sessID, &familyID, &userID, &expiresAt, &revokedAt, &replacedByID)
	_ = replacedBy
	if err != nil {
		httpx.Error(w, r, http.StatusUnauthorized, "invalid_token", "invalid refresh token", nil)
		return
	}

	if revokedAt != nil || replacedByID != nil {
		// Reuse detected: revoke entire session family
		_, _ = tx.Exec(r.Context(), `UPDATE sessions SET revoked_at = NOW() WHERE family_id = $1 AND revoked_at IS NULL`, familyID)
		_ = tx.Commit(r.Context())
		httpx.Error(w, r, http.StatusUnauthorized, "token_reused", "refresh token reuse detected", nil)
		return
	}

	if time.Now().UTC().After(expiresAt) {
		httpx.Error(w, r, http.StatusUnauthorized, "token_expired", "refresh token expired", nil)
		return
	}

	var role, name, email string
	var enabled, mustChange bool
	err = tx.QueryRow(r.Context(),
		`SELECT role, name, email, enabled, must_change_password FROM users WHERE id = $1`, userID,
	).Scan(&role, &name, &email, &enabled, &mustChange)
	if err != nil || !enabled {
		httpx.Error(w, r, http.StatusUnauthorized, "unauthorized", "account disabled", nil)
		return
	}

	rawNew, hashNew, err := security.GenerateOpaqueToken()
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "failed to rotate token", nil)
		return
	}
	var newSessID uuid.UUID
	err = tx.QueryRow(r.Context(),
		`INSERT INTO sessions (token_hash, family_id, user_id, expires_at) VALUES ($1, $2, $3, $4) RETURNING id`,
		hashNew, familyID, userID, time.Now().UTC().Add(h.refreshTTL),
	).Scan(&newSessID)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "failed to store rotated session", nil)
		return
	}

	_, err = tx.Exec(r.Context(),
		`UPDATE sessions SET revoked_at = NOW(), replaced_by = $1 WHERE id = $2`,
		newSessID, sessID,
	)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "failed to revoke old session", nil)
		return
	}

	if err := tx.Commit(r.Context()); err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "commit failed", nil)
		return
	}

	accessToken, expiresIn, err := h.jwtMgr.IssueAccessToken(userID, role)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "failed to issue access token", nil)
		return
	}

	httpx.JSON(w, http.StatusOK, map[string]any{
		"access_token":  accessToken,
		"refresh_token": rawNew,
		"expires_in":    expiresIn,
		"user": map[string]any{
			"id":                   userID,
			"role":                 role,
			"must_change_password": mustChange,
			"name":                 name,
			"email":                email,
		},
	})
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	_ = httpx.DecodeStrictJSON(r, &req, 4096)
	if req.RefreshToken != "" {
		hash := security.HashOpaqueToken(req.RefreshToken)
		var familyID uuid.UUID
		err := h.pool.QueryRow(r.Context(), `SELECT family_id FROM sessions WHERE token_hash = $1`, hash).Scan(&familyID)
		if err == nil {
			_, _ = h.pool.Exec(r.Context(), `UPDATE sessions SET revoked_at = NOW() WHERE family_id = $1 AND revoked_at IS NULL`, familyID)
		}
	} else if ac, ok := FromContext(r.Context()); ok {
		_, _ = h.pool.Exec(r.Context(), `UPDATE sessions SET revoked_at = NOW() WHERE user_id = $1 AND revoked_at IS NULL`, ac.UserID)
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	ac, ok := FromContext(r.Context())
	if !ok {
		httpx.Error(w, r, http.StatusUnauthorized, "unauthorized", "not authenticated", nil)
		return
	}
	var name, email, role string
	var mustChange bool
	err := h.pool.QueryRow(r.Context(),
		`SELECT name, email, role, must_change_password FROM users WHERE id = $1`, ac.UserID,
	).Scan(&name, &email, &role, &mustChange)
	if err != nil {
		httpx.Error(w, r, http.StatusUnauthorized, "unauthorized", "user not found", nil)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"id":                   ac.UserID,
		"role":                 role,
		"must_change_password": mustChange,
		"name":                 name,
		"email":                email,
	})
}

func (h *Handler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	ac, ok := FromContext(r.Context())
	if !ok {
		httpx.Error(w, r, http.StatusUnauthorized, "unauthorized", "not authenticated", nil)
		return
	}
	var req changePasswordRequest
	if err := httpx.DecodeStrictJSON(r, &req, 4096); err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "bad_request", "invalid JSON", nil)
		return
	}
	if err := security.ValidatePasswordLength(req.NewPassword); err != nil {
		httpx.Error(w, r, http.StatusUnprocessableEntity, "validation_error", err.Error(), map[string]string{"new_password": err.Error()})
		return
	}

	var currentHash string
	err := h.pool.QueryRow(r.Context(), `SELECT password_hash FROM users WHERE id = $1`, ac.UserID).Scan(&currentHash)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "user lookup failed", nil)
		return
	}
	valid, err := security.VerifyPassword(req.CurrentPassword, currentHash)
	if err != nil || !valid {
		httpx.Error(w, r, http.StatusUnauthorized, "invalid_credentials", "current password is incorrect", nil)
		return
	}

	newHash, err := security.HashPassword(req.NewPassword)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "failed to hash password", nil)
		return
	}

	tx, err := h.pool.Begin(r.Context())
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "db error", nil)
		return
	}
	defer tx.Rollback(r.Context())

	_, err = tx.Exec(r.Context(),
		`UPDATE users SET password_hash = $1, must_change_password = FALSE, updated_at = NOW() WHERE id = $2`,
		newHash, ac.UserID,
	)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "failed to update password", nil)
		return
	}
	_, _ = tx.Exec(r.Context(), `UPDATE sessions SET revoked_at = NOW() WHERE user_id = $1 AND revoked_at IS NULL`, ac.UserID)
	_ = tx.Commit(r.Context())
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) RegistrationUpload(w http.ResponseWriter, r *http.Request) {
	if !h.limiter.Allow("regupload:" + r.RemoteAddr) {
		httpx.Error(w, r, http.StatusTooManyRequests, "rate_limited", "too many upload attempts", nil)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, h.maxUpload+1024*64)
	if err := r.ParseMultipartForm(h.maxUpload); err != nil {
		httpx.Error(w, r, http.StatusRequestEntityTooLarge, "payload_too_large", "upload exceeds maximum size", nil)
		return
	}
	file, _, err := r.FormFile("photo")
	if err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "bad_request", "missing photo field", nil)
		return
	}
	defer file.Close()

	key, mime, size, err := h.storage.ProcessAndSave(file, h.maxUpload)
	if err != nil {
		httpx.Error(w, r, http.StatusUnprocessableEntity, "invalid_image", err.Error(), nil)
		return
	}

	rawTicket, ticketHash, err := security.GenerateOpaqueToken()
	if err != nil {
		_ = h.storage.Delete(key)
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "failed to generate ticket", nil)
		return
	}

	expiresAt := time.Now().UTC().Add(30 * time.Minute)
	var mediaID uuid.UUID
	err = h.pool.QueryRow(r.Context(),
		`INSERT INTO media (registration_ticket_hash, storage_key, mime, size, expires_at)
		 VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		ticketHash, key, mime, size, expiresAt,
	).Scan(&mediaID)
	if err != nil {
		_ = h.storage.Delete(key)
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "failed to save media record", nil)
		return
	}

	httpx.JSON(w, http.StatusCreated, map[string]any{
		"media_id":            mediaID,
		"registration_ticket": rawTicket,
		"expires_at":          expiresAt.Format(time.RFC3339),
	})
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	if !h.limiter.Allow("register:" + r.RemoteAddr) {
		httpx.Error(w, r, http.StatusTooManyRequests, "rate_limited", "too many registration attempts", nil)
		return
	}
	var req registerRequest
	if err := httpx.DecodeStrictJSON(r, &req, 16384); err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "bad_request", "invalid JSON payload", nil)
		return
	}

	fields := map[string]string{}
	if strings.TrimSpace(req.OwnerName) == "" {
		fields["owner_name"] = "required"
	}
	if strings.TrimSpace(req.ShopName) == "" {
		fields["shop_name"] = "required"
	}
	if strings.TrimSpace(req.Mobile) == "" {
		fields["mobile"] = "required"
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if !strings.Contains(email, "@") {
		fields["email"] = "valid email required"
	}
	if err := security.ValidatePasswordLength(req.Password); err != nil {
		fields["password"] = err.Error()
	}
	catID, err := uuid.Parse(req.CategoryID)
	if err != nil {
		fields["category_id"] = "valid UUID required"
	}
	photoID, err := uuid.Parse(req.PhotoID)
	if err != nil {
		fields["photo_id"] = "valid UUID required"
	}
	if req.RegistrationTicket == "" {
		fields["registration_ticket"] = "required"
	}
	if req.Zone < 1 || req.Zone > 6 {
		fields["zone"] = "must be between 1 and 6"
	}
	if req.Latitude < -90 || req.Latitude > 90 {
		fields["latitude"] = "must be between -90 and 90"
	}
	if req.Longitude < -180 || req.Longitude > 180 {
		fields["longitude"] = "must be between -180 and 180"
	}
	if len(fields) > 0 {
		httpx.Error(w, r, http.StatusUnprocessableEntity, "validation_error", "invalid registration fields", fields)
		return
	}

	passHash, err := security.HashPassword(req.Password)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "failed to hash password", nil)
		return
	}

	tx, err := h.pool.Begin(r.Context())
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "database error", nil)
		return
	}
	defer tx.Rollback(r.Context())

	var catKind string
	err = tx.QueryRow(r.Context(), `SELECT kind FROM categories WHERE id = $1`, catID).Scan(&catKind)
	if err != nil || catKind != "shop" {
		httpx.Error(w, r, http.StatusUnprocessableEntity, "validation_error", "invalid shop category", map[string]string{"category_id": "invalid shop category"})
		return
	}

	ticketHash := security.HashOpaqueToken(req.RegistrationTicket)
	var mediaExpires *time.Time
	err = tx.QueryRow(r.Context(),
		`SELECT expires_at FROM media WHERE id = $1 AND registration_ticket_hash = $2 FOR UPDATE`,
		photoID, ticketHash,
	).Scan(&mediaExpires)
	if errors.Is(err, pgx.ErrNoRows) || (mediaExpires != nil && time.Now().UTC().After(*mediaExpires)) {
		httpx.Error(w, r, http.StatusUnprocessableEntity, "invalid_ticket", "invalid or expired registration upload ticket", nil)
		return
	}
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "failed to verify ticket", nil)
		return
	}

	var ownerID uuid.UUID
	err = tx.QueryRow(r.Context(),
		`INSERT INTO users (email, phone, name, password_hash, role, enabled, must_change_password)
		 VALUES ($1, $2, $3, $4, 'owner', TRUE, FALSE) RETURNING id`,
		email, strings.TrimSpace(req.Mobile), strings.TrimSpace(req.OwnerName), passHash,
	).Scan(&ownerID)
	if err != nil {
		if strings.Contains(err.Error(), "23505") {
			httpx.Error(w, r, http.StatusConflict, "duplicate_email", "email is already registered", map[string]string{"email": "already exists"})
			return
		}
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "failed to create owner", nil)
		return
	}

	_, err = tx.Exec(r.Context(),
		`UPDATE media SET uploader_id = $1, registration_ticket_hash = NULL, expires_at = NULL WHERE id = $2`,
		ownerID, photoID,
	)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "failed to claim media", nil)
		return
	}

	var shopID uuid.UUID
	err = tx.QueryRow(r.Context(),
		`INSERT INTO shops (owner_id, name, category_id, address, zone, photo_id, latitude, longitude, approval_status, is_active)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'pending', FALSE) RETURNING id`,
		ownerID, strings.TrimSpace(req.ShopName), catID, strings.TrimSpace(req.Address), req.Zone, photoID, req.Latitude, req.Longitude,
	).Scan(&shopID)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "failed to create shop", nil)
		return
	}

	if err := tx.Commit(r.Context()); err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "commit failed", nil)
		return
	}

	accessToken, expiresIn, err := h.jwtMgr.IssueAccessToken(ownerID, "owner")
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "failed to issue token", nil)
		return
	}
	rawRefresh, hashRefresh, err := security.GenerateOpaqueToken()
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "failed to issue refresh token", nil)
		return
	}
	_, _ = h.pool.Exec(r.Context(),
		`INSERT INTO sessions (token_hash, family_id, user_id, expires_at) VALUES ($1, $2, $3, $4)`,
		hashRefresh, uuid.New(), ownerID, time.Now().UTC().Add(h.refreshTTL),
	)

	httpx.JSON(w, http.StatusCreated, map[string]any{
		"shop_id":         shopID,
		"owner_id":        ownerID,
		"approval_status": "pending",
		"is_active":       false,
		"access_token":    accessToken,
		"refresh_token":   rawRefresh,
		"expires_in":      expiresIn,
		"user": map[string]any{
			"id":                   ownerID,
			"role":                 "owner",
			"must_change_password": false,
			"name":                 strings.TrimSpace(req.OwnerName),
			"email":                email,
		},
	})
}
