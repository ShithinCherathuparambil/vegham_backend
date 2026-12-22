package products

import (
	"context"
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
)

type Handler struct {
	pool *pgxpool.Pool
}

func NewHandler(pool *pgxpool.Pool) *Handler {
	return &Handler{pool: pool}
}

type ProductDTO struct {
	ID                uuid.UUID  `json:"id"`
	ShopID            uuid.UUID  `json:"shop_id"`
	CategoryID        uuid.UUID  `json:"category_id"`
	CategoryName      string     `json:"category_name"`
	Name              string     `json:"name"`
	ImageID           *uuid.UUID `json:"image_id"`
	SellingPriceMinor int64      `json:"selling_price_minor"`
	OfferPriceMinor   *int64     `json:"offer_price_minor"`
	Unit              string     `json:"unit"`
	Quantity          string     `json:"quantity"`
	Description       string     `json:"description"`
	ManualAvailable   bool       `json:"manual_available"`
	Available         bool       `json:"available"`
	Version           int        `json:"version"`
	CreatedAt         string     `json:"created_at"`
	UpdatedAt         string     `json:"updated_at"`
}

const productSelectCols = `
	p.id, p.shop_id, p.category_id, c.name, p.name, p.image_id,
	p.selling_price_minor, p.offer_price_minor, p.unit, p.quantity::text,
	p.description, p.manual_available, (p.manual_available AND p.quantity > 0) AS available,
	p.version, p.created_at, p.updated_at
`

func scanProduct(row pgx.Row) (ProductDTO, error) {
	var p ProductDTO
	var createdAt, updatedAt time.Time
	err := row.Scan(
		&p.ID, &p.ShopID, &p.CategoryID, &p.CategoryName, &p.Name, &p.ImageID,
		&p.SellingPriceMinor, &p.OfferPriceMinor, &p.Unit, &p.Quantity,
		&p.Description, &p.ManualAvailable, &p.Available,
		&p.Version, &createdAt, &updatedAt,
	)
	if err == nil {
		p.CreatedAt = createdAt.UTC().Format(time.RFC3339)
		p.UpdatedAt = updatedAt.UTC().Format(time.RFC3339)
	}
	return p, err
}

func (h *Handler) listByShop(ctx context.Context, w http.ResponseWriter, r *http.Request, shopID uuid.UUID) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	catIDStr := r.URL.Query().Get("category_id")
	availStr := r.URL.Query().Get("available")

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	where := []string{"p.shop_id = $1", "p.deleted_at IS NULL"}
	args := []any{shopID}
	idx := 2

	if q != "" {
		where = append(where, fmt.Sprintf("p.name ILIKE $%d", idx))
		args = append(args, "%"+q+"%")
		idx++
	}
	if catIDStr != "" {
		cid, err := uuid.Parse(catIDStr)
		if err != nil {
			httpx.Error(w, r, http.StatusUnprocessableEntity, "validation_error", "invalid category_id", nil)
			return
		}
		where = append(where, fmt.Sprintf("p.category_id = $%d", idx))
		args = append(args, cid)
		idx++
	}
	if availStr != "" {
		avail, err := strconv.ParseBool(availStr)
		if err != nil {
			httpx.Error(w, r, http.StatusUnprocessableEntity, "validation_error", "invalid available filter", nil)
			return
		}
		where = append(where, fmt.Sprintf("(p.manual_available AND p.quantity > 0) = $%d", idx))
		args = append(args, avail)
		idx++
	}

	whereSQL := strings.Join(where, " AND ")
	var total int
	if err := h.pool.QueryRow(ctx, `SELECT COUNT(*) FROM products p WHERE `+whereSQL, args...).Scan(&total); err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "failed to count products", nil)
		return
	}

	args = append(args, pageSize, (page-1)*pageSize)
	rows, err := h.pool.Query(ctx,
		`SELECT `+productSelectCols+`
		 FROM products p
		 JOIN categories c ON p.category_id = c.id
		 WHERE `+whereSQL+fmt.Sprintf(" ORDER BY p.created_at DESC, p.id DESC LIMIT $%d OFFSET $%d", idx, idx+1),
		args...,
	)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "failed to list products", nil)
		return
	}
	defer rows.Close()

	items := make([]ProductDTO, 0)
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "failed to scan product", nil)
			return
		}
		items = append(items, p)
	}
	httpx.JSONList(w, http.StatusOK, items, httpx.Meta{Page: page, PageSize: pageSize, Total: total})
}

func (h *Handler) AdminListByShop(w http.ResponseWriter, r *http.Request) {
	shopID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "bad_request", "invalid shop id", nil)
		return
	}
	var exists bool
	_ = h.pool.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM shops WHERE id = $1)`, shopID).Scan(&exists)
	if !exists {
		httpx.Error(w, r, http.StatusNotFound, "not_found", "shop not found", nil)
		return
	}
	h.listByShop(r.Context(), w, r, shopID)
}

func (h *Handler) getOwnerActiveShop(ctx context.Context, userID uuid.UUID) (uuid.UUID, bool, error) {
	var shopID uuid.UUID
	var status string
	var active bool
	err := h.pool.QueryRow(ctx, `SELECT id, approval_status, is_active FROM shops WHERE owner_id = $1`, userID).Scan(&shopID, &status, &active)
	if err != nil {
		return uuid.Nil, false, err
	}
	return shopID, status == "approved" && active, nil
}

func (h *Handler) OwnerList(w http.ResponseWriter, r *http.Request) {
	ac, _ := auth.FromContext(r.Context())
	shopID, _, err := h.getOwnerActiveShop(r.Context(), ac.UserID)
	if err != nil {
		httpx.Error(w, r, http.StatusNotFound, "not_found", "shop not found", nil)
		return
	}
	h.listByShop(r.Context(), w, r, shopID)
}

type createProductRequest struct {
	Name              string     `json:"name"`
	ImageID           *uuid.UUID `json:"image_id"`
	CategoryID        string     `json:"category_id"`
	SellingPriceMinor int64      `json:"selling_price_minor"`
	OfferPriceMinor   *int64     `json:"offer_price_minor"`
	Unit              string     `json:"unit"`
	Quantity          string     `json:"quantity"`
	Description       string     `json:"description"`
	ManualAvailable   bool       `json:"manual_available"`
}

func (h *Handler) OwnerCreate(w http.ResponseWriter, r *http.Request) {
	ac, _ := auth.FromContext(r.Context())
	var req createProductRequest
	if err := httpx.DecodeStrictJSON(r, &req, 16384); err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "bad_request", "invalid JSON", nil)
		return
	}

	catID, err := uuid.Parse(req.CategoryID)
	if err != nil || strings.TrimSpace(req.Name) == "" || req.SellingPriceMinor <= 0 {
		httpx.Error(w, r, http.StatusUnprocessableEntity, "validation_error", "invalid product fields", nil)
		return
	}
	if req.OfferPriceMinor != nil && (*req.OfferPriceMinor < 0 || *req.OfferPriceMinor > req.SellingPriceMinor) {
		httpx.Error(w, r, http.StatusUnprocessableEntity, "validation_error", "offer_price_minor must be between 0 and selling_price_minor", nil)
		return
	}

	tx, err := h.pool.Begin(r.Context())
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "db error", nil)
		return
	}
	defer tx.Rollback(r.Context())

	var shopID uuid.UUID
	var status string
	var active bool
	err = tx.QueryRow(r.Context(), `SELECT id, approval_status, is_active FROM shops WHERE owner_id = $1 FOR UPDATE`, ac.UserID).Scan(&shopID, &status, &active)
	if err != nil {
		httpx.Error(w, r, http.StatusNotFound, "not_found", "shop not found", nil)
		return
	}
	if status != "approved" || !active {
		httpx.Error(w, r, http.StatusForbidden, "forbidden", "only approved active shops can create products", nil)
		return
	}

	var prodID uuid.UUID
	err = tx.QueryRow(r.Context(),
		`INSERT INTO products (shop_id, category_id, name, image_id, selling_price_minor, offer_price_minor, unit, quantity, description, manual_available)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8::numeric, $9, $10) RETURNING id`,
		shopID, catID, strings.TrimSpace(req.Name), req.ImageID, req.SellingPriceMinor, req.OfferPriceMinor, req.Unit, req.Quantity, req.Description, req.ManualAvailable,
	).Scan(&prodID)
	if err != nil {
		httpx.Error(w, r, http.StatusUnprocessableEntity, "validation_error", "failed to create product: "+err.Error(), nil)
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "commit failed", nil)
		return
	}

	row := h.pool.QueryRow(r.Context(), `SELECT `+productSelectCols+` FROM products p JOIN categories c ON p.category_id = c.id WHERE p.id = $1`, prodID)
	dto, _ := scanProduct(row)
	httpx.JSON(w, http.StatusCreated, dto)
}

func (h *Handler) OwnerGet(w http.ResponseWriter, r *http.Request) {
	ac, _ := auth.FromContext(r.Context())
	prodID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "bad_request", "invalid product id", nil)
		return
	}
	row := h.pool.QueryRow(r.Context(),
		`SELECT `+productSelectCols+`
		 FROM products p
		 JOIN categories c ON p.category_id = c.id
		 JOIN shops s ON p.shop_id = s.id
		 WHERE p.id = $1 AND s.owner_id = $2 AND p.deleted_at IS NULL`,
		prodID, ac.UserID,
	)
	dto, err := scanProduct(row)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, r, http.StatusNotFound, "not_found", "product not found", nil)
		return
	}
	httpx.JSON(w, http.StatusOK, dto)
}

func (h *Handler) OwnerDelete(w http.ResponseWriter, r *http.Request) {
	ac, _ := auth.FromContext(r.Context())
	prodID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "bad_request", "invalid product id", nil)
		return
	}
	shopID, ok, err := h.getOwnerActiveShop(r.Context(), ac.UserID)
	if err != nil {
		httpx.Error(w, r, http.StatusNotFound, "not_found", "shop not found", nil)
		return
	}
	if !ok {
		httpx.Error(w, r, http.StatusForbidden, "forbidden", "shop must be approved and active", nil)
		return
	}
	tag, err := h.pool.Exec(r.Context(),
		`UPDATE products SET deleted_at = NOW(), version = version + 1, updated_at = NOW()
		 WHERE id = $1 AND shop_id = $2 AND deleted_at IS NULL`,
		prodID, shopID,
	)
	if err != nil || tag.RowsAffected() == 0 {
		httpx.Error(w, r, http.StatusNotFound, "not_found", "product not found", nil)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) OwnerPatch(w http.ResponseWriter, r *http.Request) {
	ac, _ := auth.FromContext(r.Context())
	prodID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "bad_request", "invalid product id", nil)
		return
	}
	shopID, ok, err := h.getOwnerActiveShop(r.Context(), ac.UserID)
	if err != nil {
		httpx.Error(w, r, http.StatusNotFound, "not_found", "shop not found", nil)
		return
	}
	if !ok {
		httpx.Error(w, r, http.StatusForbidden, "forbidden", "shop must be approved and active", nil)
		return
	}

	var req struct {
		Name              *string `json:"name"`
		Category          *string `json:"category"`
		ImageID           *string `json:"image_id"`
		SellingPricePaise *int64  `json:"selling_price_paise"`
		OfferPricePaise   *int64  `json:"offer_price_paise"`
		Unit              *string `json:"unit"`
		Quantity          *string `json:"quantity"`
		Description       *string `json:"description"`
		IsAvailable       *bool   `json:"is_available"`
		Version           *int    `json:"version"`
	}
	if err := httpx.DecodeStrictJSON(r, &req, 16384); err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "bad_request", "invalid JSON", nil)
		return
	}

	tag, err := h.pool.Exec(r.Context(), `
		UPDATE products SET
			name = COALESCE($1, name),
			selling_price_minor = COALESCE($2, selling_price_minor),
			offer_price_minor = COALESCE($3, offer_price_minor),
			unit = COALESCE($4, unit),
			quantity = COALESCE($5::numeric, quantity),
			description = COALESCE($6, description),
			manual_available = COALESCE($7, manual_available),
			image_id = COALESCE($10::uuid, image_id),
			version = version + 1,
			updated_at = NOW()
		WHERE id = $8 AND shop_id = $9 AND deleted_at IS NULL
	`, req.Name, req.SellingPricePaise, req.OfferPricePaise, req.Unit, req.Quantity, req.Description, req.IsAvailable, prodID, shopID, req.ImageID)
	if err != nil || tag.RowsAffected() == 0 {
		httpx.Error(w, r, http.StatusNotFound, "not_found", "product not found", nil)
		return
	}
	h.OwnerGet(w, r)
}

func (h *Handler) OwnerAnalytics(w http.ResponseWriter, r *http.Request) {
	ac, _ := auth.FromContext(r.Context())
	shopID, ok, err := h.getOwnerActiveShop(r.Context(), ac.UserID)
	if err != nil {
		httpx.Error(w, r, http.StatusNotFound, "not_found", "shop not found", nil)
		return
	}
	if !ok {
		httpx.Error(w, r, http.StatusForbidden, "forbidden", "shop must be approved and active", nil)
		return
	}

	type cashflowPoint struct {
		Day          string `json:"day"`
		InflowMinor  int64  `json:"inflow_minor"`
		OutflowMinor int64  `json:"outflow_minor"`
	}

	rows, err := h.pool.Query(r.Context(), `
		SELECT TO_CHAR(d::date, 'Dy') AS day,
		       COALESCE(SUM(CASE WHEN t.direction = 'inflow' THEN t.amount_minor ELSE 0 END), 0) AS inflow,
		       COALESCE(SUM(CASE WHEN t.direction = 'outflow' THEN t.amount_minor ELSE 0 END), 0) AS outflow
		FROM generate_series(CURRENT_DATE - INTERVAL '6 days', CURRENT_DATE, INTERVAL '1 day') AS d
		LEFT JOIN transactions t
		  ON t.shop_id = $1 AND t.occurred_at::date = d::date
		GROUP BY d::date
		ORDER BY d::date
	`, shopID)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "db error", nil)
		return
	}
	defer rows.Close()

	cashflow := make([]cashflowPoint, 0, 7)
	for rows.Next() {
		var p cashflowPoint
		if err := rows.Scan(&p.Day, &p.InflowMinor, &p.OutflowMinor); err == nil {
			cashflow = append(cashflow, p)
		}
	}

	var upi, card, cash int
	_ = h.pool.QueryRow(r.Context(), `
		SELECT
			COALESCE(COUNT(*) FILTER (WHERE payment_type = 'upi'), 0),
			COALESCE(COUNT(*) FILTER (WHERE payment_type = 'card'), 0),
			COALESCE(COUNT(*) FILTER (WHERE payment_type = 'cash'), 0)
		FROM transactions
		WHERE shop_id = $1
	`, shopID).Scan(&upi, &card, &cash)

	httpx.JSON(w, http.StatusOK, map[string]any{
		"data": map[string]any{
			"cashflow": cashflow,
			"payment_types": map[string]int{
				"upi":  upi,
				"card": card,
				"cash": cash,
			},
		},
	})
}
