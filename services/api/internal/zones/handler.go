package zones

import (
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	httpx "vegham/api/internal/platform/http"
)

type Handler struct {
	pool *pgxpool.Pool
}

func NewHandler(pool *pgxpool.Pool) *Handler {
	return &Handler{pool: pool}
}

type ZoneDTO struct {
	ID        uuid.UUID `json:"id"`
	Number    int       `json:"number"`
	Name      string    `json:"name"`
	IsActive  bool      `json:"is_active"`
	CreatedAt string    `json:"created_at"`
	UpdatedAt string    `json:"updated_at"`
}

func (h *Handler) AdminList(w http.ResponseWriter, r *http.Request) {
	rows, err := h.pool.Query(r.Context(), `SELECT id, number, name, is_active, created_at, updated_at FROM zones ORDER BY number ASC`)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "failed to query zones", nil)
		return
	}
	defer rows.Close()

	items := make([]ZoneDTO, 0)
	for rows.Next() {
		var z ZoneDTO
		var ca, ua time.Time
		if err := rows.Scan(&z.ID, &z.Number, &z.Name, &z.IsActive, &ca, &ua); err != nil {
			httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "failed to scan zone", nil)
			return
		}
		z.CreatedAt = ca.UTC().Format(time.RFC3339)
		z.UpdatedAt = ua.UTC().Format(time.RFC3339)
		items = append(items, z)
	}
	httpx.JSON(w, http.StatusOK, items)
}

func (h *Handler) AdminCreate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Number   int    `json:"number"`
		Name     string `json:"name"`
		IsActive *bool  `json:"is_active"`
	}
	if err := httpx.DecodeStrictJSON(r, &req, 4096); err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "bad_request", "invalid JSON", nil)
		return
	}
	name := strings.TrimSpace(req.Name)
	if req.Number < 1 || name == "" {
		httpx.Error(w, r, http.StatusUnprocessableEntity, "validation_error", "number (>=1) and name are required", nil)
		return
	}
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}
	var z ZoneDTO
	var ca, ua time.Time
	err := h.pool.QueryRow(r.Context(),
		`INSERT INTO zones (number, name, is_active) VALUES ($1, $2, $3) RETURNING id, number, name, is_active, created_at, updated_at`,
		req.Number, name, active,
	).Scan(&z.ID, &z.Number, &z.Name, &z.IsActive, &ca, &ua)
	if err != nil {
		httpx.Error(w, r, http.StatusConflict, "conflict", "zone number already exists", nil)
		return
	}
	z.CreatedAt = ca.UTC().Format(time.RFC3339)
	z.UpdatedAt = ua.UTC().Format(time.RFC3339)
	httpx.JSON(w, http.StatusCreated, z)
}

func (h *Handler) AdminPatch(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "bad_request", "invalid zone id", nil)
		return
	}
	var req struct {
		Number   *int    `json:"number"`
		Name     *string `json:"name"`
		IsActive *bool   `json:"is_active"`
	}
	if err := httpx.DecodeStrictJSON(r, &req, 4096); err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "bad_request", "invalid JSON", nil)
		return
	}
	var z ZoneDTO
	var ca, ua time.Time
	err = h.pool.QueryRow(r.Context(), `
		UPDATE zones SET
			number = COALESCE($1, number),
			name = COALESCE(NULLIF(TRIM($2), ''), name),
			is_active = COALESCE($3, is_active),
			updated_at = NOW()
		WHERE id = $4
		RETURNING id, number, name, is_active, created_at, updated_at`,
		req.Number, req.Name, req.IsActive, id,
	).Scan(&z.ID, &z.Number, &z.Name, &z.IsActive, &ca, &ua)
	if err != nil {
		httpx.Error(w, r, http.StatusNotFound, "not_found", "zone not found or duplicate number", nil)
		return
	}
	z.CreatedAt = ca.UTC().Format(time.RFC3339)
	z.UpdatedAt = ua.UTC().Format(time.RFC3339)
	httpx.JSON(w, http.StatusOK, z)
}

func (h *Handler) AdminDelete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "bad_request", "invalid zone id", nil)
		return
	}
	tag, err := h.pool.Exec(r.Context(), `DELETE FROM zones WHERE id = $1`, id)
	if err != nil || tag.RowsAffected() == 0 {
		httpx.Error(w, r, http.StatusNotFound, "not_found", "zone not found", nil)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
