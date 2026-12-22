package catalog

import (
	"net/http"
	"strings"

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

type CategoryDTO struct {
	ID                    uuid.UUID  `json:"id"`
	Kind                  string     `json:"kind"`
	Name                  string     `json:"name"`
	ParentID              *uuid.UUID `json:"parent_id"`
	ParentName            *string    `json:"parent_name,omitempty"`
	AllowAllSubcategories bool       `json:"allow_all_subcategories"`
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	kind := r.URL.Query().Get("kind")
	if kind != "shop" && kind != "product" {
		httpx.Error(w, r, http.StatusUnprocessableEntity, "validation_error", "kind must be 'shop' or 'product'", map[string]string{"kind": "must be shop or product"})
		return
	}
	parentIDStr := r.URL.Query().Get("parent_id")

	var query string
	var args []any
	if parentIDStr != "" {
		pid, err := uuid.Parse(parentIDStr)
		if err != nil {
			httpx.Error(w, r, http.StatusUnprocessableEntity, "validation_error", "invalid parent_id", nil)
			return
		}
		var allowAll bool
		_ = h.pool.QueryRow(r.Context(), `SELECT allow_all_subcategories FROM categories WHERE id = $1`, pid).Scan(&allowAll)
		if allowAll {
			query = `SELECT c.id, c.kind, c.name, c.parent_id, p.name, c.allow_all_subcategories FROM categories c LEFT JOIN categories p ON c.parent_id = p.id WHERE c.kind = $1 ORDER BY c.name ASC`
			args = []any{kind}
		} else {
			query = `SELECT c.id, c.kind, c.name, c.parent_id, p.name, c.allow_all_subcategories FROM categories c LEFT JOIN categories p ON c.parent_id = p.id WHERE c.kind = $1 AND c.parent_id = $2 ORDER BY c.name ASC`
			args = []any{kind, pid}
		}
	} else {
		query = `SELECT c.id, c.kind, c.name, c.parent_id, p.name, c.allow_all_subcategories FROM categories c LEFT JOIN categories p ON c.parent_id = p.id WHERE c.kind = $1 ORDER BY c.name ASC`
		args = []any{kind}
	}

	rows, err := h.pool.Query(r.Context(), query, args...)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "failed to query categories", nil)
		return
	}
	defer rows.Close()

	items := make([]CategoryDTO, 0)
	for rows.Next() {
		var c CategoryDTO
		if err := rows.Scan(&c.ID, &c.Kind, &c.Name, &c.ParentID, &c.ParentName, &c.AllowAllSubcategories); err != nil {
			httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "failed to scan category", nil)
			return
		}
		items = append(items, c)
	}
	httpx.JSON(w, http.StatusOK, items)
}

func (h *Handler) AdminListAll(w http.ResponseWriter, r *http.Request) {
	kind := r.URL.Query().Get("kind")
	parentIDStr := r.URL.Query().Get("parent_id")

	where := []string{"1=1"}
	args := []any{}
	if kind == "shop" || kind == "product" {
		where = append(where, "c.kind = $1")
		args = append(args, kind)
	}
	if parentIDStr != "" {
		pid, err := uuid.Parse(parentIDStr)
		if err != nil {
			httpx.Error(w, r, http.StatusUnprocessableEntity, "validation_error", "invalid parent_id", nil)
			return
		}
		where = append(where, "c.parent_id = $"+string(rune('1'+len(args))))
		args = append(args, pid)
	}

	query := `SELECT c.id, c.kind, c.name, c.parent_id, p.name, c.allow_all_subcategories
		FROM categories c
		LEFT JOIN categories p ON c.parent_id = p.id
		WHERE ` + strings.Join(where, " AND ") + ` ORDER BY c.kind ASC, p.name ASC NULLS FIRST, c.name ASC`

	rows, err := h.pool.Query(r.Context(), query, args...)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "failed to query categories", nil)
		return
	}
	defer rows.Close()

	items := make([]CategoryDTO, 0)
	for rows.Next() {
		var c CategoryDTO
		if err := rows.Scan(&c.ID, &c.Kind, &c.Name, &c.ParentID, &c.ParentName, &c.AllowAllSubcategories); err != nil {
			httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "failed to scan category", nil)
			return
		}
		items = append(items, c)
	}
	httpx.JSON(w, http.StatusOK, items)
}

func (h *Handler) AdminCreate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Kind                  string     `json:"kind"`
		Name                  string     `json:"name"`
		ParentID              *uuid.UUID `json:"parent_id"`
		AllowAllSubcategories bool       `json:"allow_all_subcategories"`
	}
	if err := httpx.DecodeStrictJSON(r, &req, 4096); err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "bad_request", "invalid JSON", nil)
		return
	}
	name := strings.TrimSpace(req.Name)
	if (req.Kind != "shop" && req.Kind != "product") || name == "" {
		httpx.Error(w, r, http.StatusUnprocessableEntity, "validation_error", "kind (shop|product) and name are required", nil)
		return
	}
	if req.Kind == "product" && req.ParentID == nil {
		httpx.Error(w, r, http.StatusUnprocessableEntity, "validation_error", "parent_id is required for subcategories", nil)
		return
	}
	if req.Kind == "shop" {
		req.ParentID = nil
	}

	var c CategoryDTO
	err := h.pool.QueryRow(r.Context(),
		`INSERT INTO categories (kind, name, parent_id, allow_all_subcategories) VALUES ($1, $2, $3, $4) RETURNING id, kind, name, parent_id, allow_all_subcategories`,
		req.Kind, name, req.ParentID, req.Kind == "shop" && req.AllowAllSubcategories,
	).Scan(&c.ID, &c.Kind, &c.Name, &c.ParentID, &c.AllowAllSubcategories)
	if err != nil {
		httpx.Error(w, r, http.StatusConflict, "conflict", "category already exists", nil)
		return
	}
	httpx.JSON(w, http.StatusCreated, c)
}

func (h *Handler) AdminPatch(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "bad_request", "invalid category id", nil)
		return
	}
	var req struct {
		Name                  *string    `json:"name"`
		ParentID              *uuid.UUID `json:"parent_id"`
		AllowAllSubcategories *bool      `json:"allow_all_subcategories"`
	}
	if err := httpx.DecodeStrictJSON(r, &req, 4096); err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "bad_request", "invalid JSON", nil)
		return
	}
	var c CategoryDTO
	err = h.pool.QueryRow(r.Context(),
		`UPDATE categories SET
			name = COALESCE(NULLIF(TRIM($1), ''), name),
			parent_id = COALESCE($2, parent_id),
			allow_all_subcategories = COALESCE($3, allow_all_subcategories)
		 WHERE id = $4 RETURNING id, kind, name, parent_id, allow_all_subcategories`,
		req.Name, req.ParentID, req.AllowAllSubcategories, id,
	).Scan(&c.ID, &c.Kind, &c.Name, &c.ParentID, &c.AllowAllSubcategories)
	if err != nil {
		httpx.Error(w, r, http.StatusNotFound, "not_found", "category not found or duplicate name", nil)
		return
	}
	httpx.JSON(w, http.StatusOK, c)
}

func (h *Handler) AdminDelete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "bad_request", "invalid category id", nil)
		return
	}
	tag, err := h.pool.Exec(r.Context(), `DELETE FROM categories WHERE id = $1`, id)
	if err != nil {
		httpx.Error(w, r, http.StatusConflict, "in_use", "category is referenced by existing shops, products, or subcategories", nil)
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.Error(w, r, http.StatusNotFound, "not_found", "category not found", nil)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
