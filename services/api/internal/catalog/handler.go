package catalog

import (
	"net/http"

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
	ID   uuid.UUID `json:"id"`
	Kind string    `json:"kind"`
	Name string    `json:"name"`
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	kind := r.URL.Query().Get("kind")
	if kind != "shop" && kind != "product" {
		httpx.Error(w, r, http.StatusUnprocessableEntity, "validation_error", "kind must be 'shop' or 'product'", map[string]string{"kind": "must be shop or product"})
		return
	}

	rows, err := h.pool.Query(r.Context(), `SELECT id, kind, name FROM categories WHERE kind = $1 ORDER BY name ASC`, kind)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "failed to query categories", nil)
		return
	}
	defer rows.Close()

	items := make([]CategoryDTO, 0)
	for rows.Next() {
		var c CategoryDTO
		if err := rows.Scan(&c.ID, &c.Kind, &c.Name); err != nil {
			httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "failed to scan category", nil)
			return
		}
		items = append(items, c)
	}
	httpx.JSON(w, http.StatusOK, items)
}
