package dashboard

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	httpx "vegham/api/internal/platform/http"
)

type Handler struct {
	pool *pgxpool.Pool
}

func NewHandler(pool *pgxpool.Pool) *Handler {
	return &Handler{pool: pool}
}

type MetricsDTO struct {
	TotalShops    int `json:"total_shops"`
	ActiveShops   int `json:"active_shops"`
	PendingShops  int `json:"pending_shops"`
	RejectedShops int `json:"rejected_shops"`
	TotalProducts int `json:"total_products"`
}

func (h *Handler) GetMetrics(w http.ResponseWriter, r *http.Request) {
	var m MetricsDTO
	err := h.pool.QueryRow(r.Context(), `
		SELECT
			(SELECT COUNT(*) FROM shops) AS total_shops,
			(SELECT COUNT(*) FROM shops WHERE approval_status = 'approved' AND is_active = TRUE) AS active_shops,
			(SELECT COUNT(*) FROM shops WHERE approval_status = 'pending') AS pending_shops,
			(SELECT COUNT(*) FROM shops WHERE approval_status = 'rejected') AS rejected_shops,
			(SELECT COUNT(*) FROM products WHERE deleted_at IS NULL) AS total_products
	`).Scan(&m.TotalShops, &m.ActiveShops, &m.PendingShops, &m.RejectedShops, &m.TotalProducts)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "failed to fetch dashboard metrics", nil)
		return
	}
	httpx.JSON(w, http.StatusOK, m)
}
