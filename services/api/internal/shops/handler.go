package shops

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"vegham/api/internal/auth"
	httpx "vegham/api/internal/platform/http"
	"vegham/api/internal/platform/security"
)

type Handler struct {
	pool *pgxpool.Pool
}

func NewHandler(pool *pgxpool.Pool) *Handler {
	return &Handler{pool: pool}
}

type OwnerDTO struct {
	ID     uuid.UUID `json:"id"`
	Name   string    `json:"name"`
	Email  string    `json:"email"`
	Mobile string    `json:"mobile"`
}

type CategoryRefDTO struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type ShopDTO struct {
	ID              uuid.UUID      `json:"id"`
	Owner           OwnerDTO       `json:"owner"`
	Name            string         `json:"name"`
	Category        CategoryRefDTO `json:"category"`
	Address         string         `json:"address"`
	Zone            int            `json:"zone"`
	ZoneName        string         `json:"zone_name"`
	PhotoID         *uuid.UUID     `json:"photo_id"`
	Latitude        float64        `json:"latitude"`
	Longitude       float64        `json:"longitude"`
	ApprovalStatus  string         `json:"approval_status"`
	IsActive        bool           `json:"is_active"`
	RejectionReason *string        `json:"rejection_reason"`
	Version         int            `json:"version"`
	CreatedAt       string         `json:"created_at"`
	UpdatedAt       string         `json:"updated_at"`
}

const shopSelectCols = `
	s.id, u.id, u.name, u.email, u.phone,
	s.name, c.id, c.name, s.address, s.zone, COALESCE(z.name, 'Zone ' || s.zone::text),
	s.photo_id, s.latitude, s.longitude, s.approval_status,
	s.is_active, s.rejection_reason, s.version, s.created_at, s.updated_at
`

func scanShop(row pgx.Row) (ShopDTO, error) {
	var s ShopDTO
	var createdAt, updatedAt time.Time
	err := row.Scan(
		&s.ID, &s.Owner.ID, &s.Owner.Name, &s.Owner.Email, &s.Owner.Mobile,
		&s.Name, &s.Category.ID, &s.Category.Name, &s.Address, &s.Zone, &s.ZoneName,
		&s.PhotoID, &s.Latitude, &s.Longitude, &s.ApprovalStatus,
		&s.IsActive, &s.RejectionReason, &s.Version, &createdAt, &updatedAt,
	)
	if err == nil {
		s.CreatedAt = createdAt.UTC().Format(time.RFC3339)
		s.UpdatedAt = updatedAt.UTC().Format(time.RFC3339)
	}
	return s, err
}

func (h *Handler) fetchShopByID(ctx context.Context, id uuid.UUID) (ShopDTO, error) {
	row := h.pool.QueryRow(ctx, `SELECT `+shopSelectCols+`
		FROM shops s
		JOIN users u ON s.owner_id = u.id
		JOIN categories c ON s.category_id = c.id
		LEFT JOIN zones z ON s.zone = z.number
		WHERE s.id = $1`, id)
	return scanShop(row)
}

func (h *Handler) AdminList(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	catIDStr := r.URL.Query().Get("category_id")
	zoneStr := r.URL.Query().Get("zone")
	status := r.URL.Query().Get("approval_status")
	activeStr := r.URL.Query().Get("is_active")

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	where := []string{"1=1"}
	args := []any{}
	idx := 1

	if q != "" {
		where = append(where, fmt.Sprintf("(s.name ILIKE $%d OR u.name ILIKE $%d OR u.email ILIKE $%d)", idx, idx, idx))
		args = append(args, "%"+q+"%")
		idx++
	}
	if catIDStr != "" {
		catID, err := uuid.Parse(catIDStr)
		if err != nil {
			httpx.Error(w, r, http.StatusUnprocessableEntity, "validation_error", "invalid category_id", nil)
			return
		}
		where = append(where, fmt.Sprintf("s.category_id = $%d", idx))
		args = append(args, catID)
		idx++
	}
	if zoneStr != "" {
		zone, err := strconv.Atoi(zoneStr)
		if err != nil || zone < 1 || zone > 6 {
			httpx.Error(w, r, http.StatusUnprocessableEntity, "validation_error", "zone must be 1..6", nil)
			return
		}
		where = append(where, fmt.Sprintf("s.zone = $%d", idx))
		args = append(args, zone)
		idx++
	}
	if status != "" {
		if status != "pending" && status != "approved" && status != "rejected" {
			httpx.Error(w, r, http.StatusUnprocessableEntity, "validation_error", "invalid approval_status", nil)
			return
		}
		where = append(where, fmt.Sprintf("s.approval_status = $%d", idx))
		args = append(args, status)
		idx++
	}
	if activeStr != "" {
		active, err := strconv.ParseBool(activeStr)
		if err != nil {
			httpx.Error(w, r, http.StatusUnprocessableEntity, "validation_error", "invalid is_active", nil)
			return
		}
		where = append(where, fmt.Sprintf("s.is_active = $%d", idx))
		args = append(args, active)
		idx++
	}

	whereSQL := strings.Join(where, " AND ")
	var total int
	err := h.pool.QueryRow(r.Context(),
		`SELECT COUNT(*) FROM shops s JOIN users u ON s.owner_id = u.id WHERE `+whereSQL, args...,
	).Scan(&total)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "failed to count shops", nil)
		return
	}

	args = append(args, pageSize, (page-1)*pageSize)
	rows, err := h.pool.Query(r.Context(),
		`SELECT `+shopSelectCols+`
		 FROM shops s
		 JOIN users u ON s.owner_id = u.id
		 JOIN categories c ON s.category_id = c.id
		 LEFT JOIN zones z ON s.zone = z.number
		 WHERE `+whereSQL+fmt.Sprintf(" ORDER BY s.created_at DESC, s.id DESC LIMIT $%d OFFSET $%d", idx, idx+1),
		args...,
	)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "failed to list shops", nil)
		return
	}
	defer rows.Close()

	items := make([]ShopDTO, 0)
	for rows.Next() {
		s, err := scanShop(rows)
		if err != nil {
			httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "failed to scan shop", nil)
			return
		}
		items = append(items, s)
	}

	httpx.JSONList(w, http.StatusOK, items, httpx.Meta{
		Page:     page,
		PageSize: pageSize,
		Total:    total,
	})
}

type adminCreateShopRequest struct {
	OwnerName  string     `json:"owner_name"`
	ShopName   string     `json:"shop_name"`
	Mobile     string     `json:"mobile"`
	Email      string     `json:"email"`
	Password   string     `json:"password"`
	CategoryID string     `json:"category_id"`
	Address    string     `json:"address"`
	Zone       int        `json:"zone"`
	PhotoID    *uuid.UUID `json:"photo_id"`
	Latitude   float64    `json:"latitude"`
	Longitude  float64    `json:"longitude"`
}

func (h *Handler) AdminCreate(w http.ResponseWriter, r *http.Request) {
	var req adminCreateShopRequest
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
	if req.Zone < 1 || req.Zone > 6 {
		fields["zone"] = "must be 1..6"
	}
	if req.Latitude < -90 || req.Latitude > 90 {
		fields["latitude"] = "must be -90..90"
	}
	if req.Longitude < -180 || req.Longitude > 180 {
		fields["longitude"] = "must be -180..180"
	}
	if len(fields) > 0 {
		httpx.Error(w, r, http.StatusUnprocessableEntity, "validation_error", "invalid shop fields", fields)
		return
	}

	passHash, err := security.HashPassword(req.Password)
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

	var catKind string
	err = tx.QueryRow(r.Context(), `SELECT kind FROM categories WHERE id = $1`, catID).Scan(&catKind)
	if err != nil || catKind != "shop" {
		httpx.Error(w, r, http.StatusUnprocessableEntity, "validation_error", "invalid shop category", map[string]string{"category_id": "invalid shop category"})
		return
	}

	var ownerID uuid.UUID
	err = tx.QueryRow(r.Context(),
		`INSERT INTO users (email, phone, name, password_hash, role, enabled, must_change_password)
		 VALUES ($1, $2, $3, $4, 'owner', TRUE, TRUE) RETURNING id`,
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

	var shopID uuid.UUID
	err = tx.QueryRow(r.Context(),
		`INSERT INTO shops (owner_id, name, category_id, address, zone, photo_id, latitude, longitude, approval_status, is_active)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'pending', FALSE) RETURNING id`,
		ownerID, strings.TrimSpace(req.ShopName), catID, strings.TrimSpace(req.Address), req.Zone, req.PhotoID, req.Latitude, req.Longitude,
	).Scan(&shopID)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "failed to create shop", nil)
		return
	}

	if err := tx.Commit(r.Context()); err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "commit failed", nil)
		return
	}

	dto, err := h.fetchShopByID(r.Context(), shopID)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "created but failed to fetch shop", nil)
		return
	}
	httpx.JSON(w, http.StatusCreated, dto)
}

func (h *Handler) AdminGet(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "bad_request", "invalid shop id", nil)
		return
	}
	dto, err := h.fetchShopByID(r.Context(), id)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, r, http.StatusNotFound, "not_found", "shop not found", nil)
		return
	}
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "failed to fetch shop", nil)
		return
	}
	httpx.JSON(w, http.StatusOK, dto)
}

type patchShopRequest struct {
	Name       *string    `json:"name"`
	CategoryID *string    `json:"category_id"`
	Address    *string    `json:"address"`
	Zone       *int       `json:"zone"`
	PhotoID    *uuid.UUID `json:"photo_id"`
	Latitude   *float64   `json:"latitude"`
	Longitude  *float64   `json:"longitude"`
	Version    int        `json:"version"`
}

func (h *Handler) AdminPatch(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "bad_request", "invalid shop id", nil)
		return
	}
	var req patchShopRequest
	if err := httpx.DecodeStrictJSON(r, &req, 16384); err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "bad_request", "invalid JSON payload", nil)
		return
	}
	if req.Version < 1 {
		httpx.Error(w, r, http.StatusUnprocessableEntity, "validation_error", "version is required", map[string]string{"version": "required"})
		return
	}
	h.applyShopPatch(w, r, id, req, false)
}

func (h *Handler) applyShopPatch(w http.ResponseWriter, r *http.Request, shopID uuid.UUID, req patchShopRequest, ownerOnlyPendingOrRejected bool) {
	tx, err := h.pool.Begin(r.Context())
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "db error", nil)
		return
	}
	defer tx.Rollback(r.Context())

	var curName, curAddr, curStatus string
	var curCatID uuid.UUID
	var curZone, curVersion int
	var curPhotoID *uuid.UUID
	var curLat, curLng float64
	err = tx.QueryRow(r.Context(),
		`SELECT name, category_id, address, zone, photo_id, latitude, longitude, approval_status, version
		 FROM shops WHERE id = $1 FOR UPDATE`, shopID,
	).Scan(&curName, &curCatID, &curAddr, &curZone, &curPhotoID, &curLat, &curLng, &curStatus, &curVersion)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, r, http.StatusNotFound, "not_found", "shop not found", nil)
		return
	}
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "failed to lock shop", nil)
		return
	}

	if ownerOnlyPendingOrRejected && curStatus != "pending" && curStatus != "rejected" {
		httpx.Error(w, r, http.StatusForbidden, "forbidden", "only pending or rejected shops can be edited by owner", nil)
		return
	}
	if curVersion != req.Version {
		httpx.Error(w, r, http.StatusConflict, "stale_version", "shop was modified by another request", nil)
		return
	}

	if req.Name != nil && strings.TrimSpace(*req.Name) != "" {
		curName = strings.TrimSpace(*req.Name)
	}
	if req.Address != nil && strings.TrimSpace(*req.Address) != "" {
		curAddr = strings.TrimSpace(*req.Address)
	}
	if req.Zone != nil {
		if *req.Zone < 1 || *req.Zone > 6 {
			httpx.Error(w, r, http.StatusUnprocessableEntity, "validation_error", "zone must be 1..6", nil)
			return
		}
		curZone = *req.Zone
	}
	if req.CategoryID != nil {
		cid, err := uuid.Parse(*req.CategoryID)
		if err != nil {
			httpx.Error(w, r, http.StatusUnprocessableEntity, "validation_error", "invalid category_id", nil)
			return
		}
		var kind string
		if err := tx.QueryRow(r.Context(), `SELECT kind FROM categories WHERE id = $1`, cid).Scan(&kind); err != nil || kind != "shop" {
			httpx.Error(w, r, http.StatusUnprocessableEntity, "validation_error", "invalid shop category", nil)
			return
		}
		curCatID = cid
	}
	if req.PhotoID != nil {
		curPhotoID = req.PhotoID
	}
	if req.Latitude != nil {
		if *req.Latitude < -90 || *req.Latitude > 90 {
			httpx.Error(w, r, http.StatusUnprocessableEntity, "validation_error", "invalid latitude", nil)
			return
		}
		curLat = *req.Latitude
	}
	if req.Longitude != nil {
		if *req.Longitude < -180 || *req.Longitude > 180 {
			httpx.Error(w, r, http.StatusUnprocessableEntity, "validation_error", "invalid longitude", nil)
			return
		}
		curLng = *req.Longitude
	}

	_, err = tx.Exec(r.Context(),
		`UPDATE shops SET name=$1, category_id=$2, address=$3, zone=$4, photo_id=$5, latitude=$6, longitude=$7,
		 version = version + 1, updated_at = NOW() WHERE id = $8`,
		curName, curCatID, curAddr, curZone, curPhotoID, curLat, curLng, shopID,
	)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "failed to update shop", nil)
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "commit failed", nil)
		return
	}

	dto, err := h.fetchShopByID(r.Context(), shopID)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "updated but failed to fetch", nil)
		return
	}
	httpx.JSON(w, http.StatusOK, dto)
}

type approvalRequest struct {
	Decision string  `json:"decision"`
	Reason   *string `json:"reason"`
	Version  int     `json:"version"`
}

func (h *Handler) AdminApproval(w http.ResponseWriter, r *http.Request) {
	ac, _ := auth.FromContext(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "bad_request", "invalid shop id", nil)
		return
	}
	var req approvalRequest
	if err := httpx.DecodeStrictJSON(r, &req, 4096); err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "bad_request", "invalid JSON", nil)
		return
	}
	if req.Decision != "approved" && req.Decision != "rejected" {
		httpx.Error(w, r, http.StatusUnprocessableEntity, "validation_error", "decision must be approved or rejected", nil)
		return
	}
	reason := ""
	if req.Reason != nil {
		reason = strings.TrimSpace(*req.Reason)
	}
	if req.Decision == "rejected" && reason == "" {
		httpx.Error(w, r, http.StatusUnprocessableEntity, "validation_error", "reason is required when rejecting", map[string]string{"reason": "required"})
		return
	}

	tx, err := h.pool.Begin(r.Context())
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "db error", nil)
		return
	}
	defer tx.Rollback(r.Context())

	var curStatus string
	var curActive bool
	var curVersion int
	err = tx.QueryRow(r.Context(),
		`SELECT approval_status, is_active, version FROM shops WHERE id = $1 FOR UPDATE`, id,
	).Scan(&curStatus, &curActive, &curVersion)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, r, http.StatusNotFound, "not_found", "shop not found", nil)
		return
	}
	if curVersion != req.Version {
		httpx.Error(w, r, http.StatusConflict, "stale_version", "shop was modified by another request", nil)
		return
	}

	newActive := req.Decision == "approved"
	var reasonPtr *string
	if req.Decision == "rejected" {
		reasonPtr = &reason
	}

	_, err = tx.Exec(r.Context(),
		`UPDATE shops SET approval_status = $1, is_active = $2, rejection_reason = $3, version = version + 1, updated_at = NOW() WHERE id = $4`,
		req.Decision, newActive, reasonPtr, id,
	)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "failed to update approval", nil)
		return
	}

	beforeJSON, _ := json.Marshal(map[string]any{"approval_status": curStatus, "is_active": curActive})
	afterJSON, _ := json.Marshal(map[string]any{"approval_status": req.Decision, "is_active": newActive})
	_, _ = tx.Exec(r.Context(),
		`INSERT INTO audit_events (actor_id, action, target_id, before_state, after_state) VALUES ($1, $2, $3, $4, $5)`,
		ac.UserID, "shop.approval."+req.Decision, id, beforeJSON, afterJSON,
	)

	if err := tx.Commit(r.Context()); err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "commit failed", nil)
		return
	}

	dto, _ := h.fetchShopByID(r.Context(), id)
	httpx.JSON(w, http.StatusOK, dto)
}

type activationRequest struct {
	IsActive bool `json:"is_active"`
	Version  int  `json:"version"`
}

func (h *Handler) AdminActivation(w http.ResponseWriter, r *http.Request) {
	ac, _ := auth.FromContext(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "bad_request", "invalid shop id", nil)
		return
	}
	var req activationRequest
	if err := httpx.DecodeStrictJSON(r, &req, 4096); err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "bad_request", "invalid JSON", nil)
		return
	}

	tx, err := h.pool.Begin(r.Context())
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "db error", nil)
		return
	}
	defer tx.Rollback(r.Context())

	var curStatus string
	var curActive bool
	var curVersion int
	err = tx.QueryRow(r.Context(),
		`SELECT approval_status, is_active, version FROM shops WHERE id = $1 FOR UPDATE`, id,
	).Scan(&curStatus, &curActive, &curVersion)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, r, http.StatusNotFound, "not_found", "shop not found", nil)
		return
	}
	if curVersion != req.Version {
		httpx.Error(w, r, http.StatusConflict, "stale_version", "shop was modified by another request", nil)
		return
	}
	if req.IsActive && curStatus != "approved" {
		httpx.Error(w, r, http.StatusForbidden, "forbidden", "only approved shops can be activated", nil)
		return
	}

	_, err = tx.Exec(r.Context(),
		`UPDATE shops SET is_active = $1, version = version + 1, updated_at = NOW() WHERE id = $2`,
		req.IsActive, id,
	)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "failed to update activation", nil)
		return
	}

	beforeJSON, _ := json.Marshal(map[string]any{"is_active": curActive})
	afterJSON, _ := json.Marshal(map[string]any{"is_active": req.IsActive})
	_, _ = tx.Exec(r.Context(),
		`INSERT INTO audit_events (actor_id, action, target_id, before_state, after_state) VALUES ($1, $2, $3, $4, $5)`,
		ac.UserID, "shop.activation", id, beforeJSON, afterJSON,
	)

	if err := tx.Commit(r.Context()); err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "commit failed", nil)
		return
	}

	dto, _ := h.fetchShopByID(r.Context(), id)
	httpx.JSON(w, http.StatusOK, dto)
}

func (h *Handler) OwnerGet(w http.ResponseWriter, r *http.Request) {
	ac, _ := auth.FromContext(r.Context())
	var shopID uuid.UUID
	err := h.pool.QueryRow(r.Context(), `SELECT id FROM shops WHERE owner_id = $1`, ac.UserID).Scan(&shopID)
	if err != nil {
		httpx.Error(w, r, http.StatusNotFound, "not_found", "shop not found", nil)
		return
	}
	dto, err := h.fetchShopByID(r.Context(), shopID)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "failed to fetch shop", nil)
		return
	}
	httpx.JSON(w, http.StatusOK, dto)
}

func (h *Handler) OwnerPatch(w http.ResponseWriter, r *http.Request) {
	ac, _ := auth.FromContext(r.Context())
	var shopID uuid.UUID
	if err := h.pool.QueryRow(r.Context(), `SELECT id FROM shops WHERE owner_id = $1`, ac.UserID).Scan(&shopID); err != nil {
		httpx.Error(w, r, http.StatusNotFound, "not_found", "shop not found", nil)
		return
	}
	var req patchShopRequest
	if err := httpx.DecodeStrictJSON(r, &req, 16384); err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "bad_request", "invalid JSON", nil)
		return
	}
	h.applyShopPatch(w, r, shopID, req, true)
}

func (h *Handler) OwnerResubmit(w http.ResponseWriter, r *http.Request) {
	ac, _ := auth.FromContext(r.Context())
	tx, err := h.pool.Begin(r.Context())
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "db error", nil)
		return
	}
	defer tx.Rollback(r.Context())

	var shopID uuid.UUID
	var status string
	err = tx.QueryRow(r.Context(), `SELECT id, approval_status FROM shops WHERE owner_id = $1 FOR UPDATE`, ac.UserID).Scan(&shopID, &status)
	if err != nil {
		httpx.Error(w, r, http.StatusNotFound, "not_found", "shop not found", nil)
		return
	}
	if status != "rejected" {
		httpx.Error(w, r, http.StatusForbidden, "forbidden", "only rejected shops can be resubmitted", nil)
		return
	}

	_, err = tx.Exec(r.Context(),
		`UPDATE shops SET approval_status = 'pending', rejection_reason = NULL, version = version + 1, updated_at = NOW() WHERE id = $1`,
		shopID,
	)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "failed to resubmit", nil)
		return
	}
	_ = tx.Commit(r.Context())

	dto, _ := h.fetchShopByID(r.Context(), shopID)
	httpx.JSON(w, http.StatusOK, dto)
}
