package media

import (
	"io"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"vegham/api/internal/auth"
	httpx "vegham/api/internal/platform/http"
	"vegham/api/internal/platform/storage"
)

type Handler struct {
	pool      *pgxpool.Pool
	storage   *storage.LocalStorage
	maxUpload int64
}

func NewHandler(pool *pgxpool.Pool, st *storage.LocalStorage, maxUpload int64) *Handler {
	return &Handler{pool: pool, storage: st, maxUpload: maxUpload}
}

func (h *Handler) Upload(w http.ResponseWriter, r *http.Request) {
	ac, ok := auth.FromContext(r.Context())
	if !ok {
		httpx.Error(w, r, http.StatusUnauthorized, "unauthorized", "not authenticated", nil)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, h.maxUpload+1024*64)
	if err := r.ParseMultipartForm(h.maxUpload); err != nil {
		httpx.Error(w, r, http.StatusRequestEntityTooLarge, "payload_too_large", "upload exceeds maximum size", nil)
		return
	}
	file, _, err := r.FormFile("file")
	if err != nil {
		file, _, err = r.FormFile("photo")
		if err != nil {
			httpx.Error(w, r, http.StatusBadRequest, "bad_request", "missing file or photo field", nil)
			return
		}
	}
	defer file.Close()

	key, mime, size, err := h.storage.ProcessAndSave(file, h.maxUpload)
	if err != nil {
		httpx.Error(w, r, http.StatusUnprocessableEntity, "invalid_image", err.Error(), nil)
		return
	}

	var id uuid.UUID
	err = h.pool.QueryRow(r.Context(),
		`INSERT INTO media (uploader_id, storage_key, mime, size) VALUES ($1, $2, $3, $4) RETURNING id`,
		ac.UserID, key, mime, size,
	).Scan(&id)
	if err != nil {
		_ = h.storage.Delete(key)
		httpx.Error(w, r, http.StatusInternalServerError, "internal_error", "failed to save media", nil)
		return
	}

	httpx.JSON(w, http.StatusCreated, map[string]any{
		"id":   id,
		"mime": mime,
		"size": size,
	})
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	ac, ok := auth.FromContext(r.Context())
	if !ok {
		httpx.Error(w, r, http.StatusUnauthorized, "unauthorized", "not authenticated", nil)
		return
	}
	mediaID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "bad_request", "invalid media id", nil)
		return
	}

	var storageKey, mime string
	var uploaderID *uuid.UUID
	err = h.pool.QueryRow(r.Context(),
		`SELECT storage_key, mime, uploader_id FROM media WHERE id = $1`, mediaID,
	).Scan(&storageKey, &mime, &uploaderID)
	if err != nil {
		httpx.Error(w, r, http.StatusNotFound, "not_found", "media not found", nil)
		return
	}

	if ac.Role != "admin" {
		authorized := uploaderID != nil && *uploaderID == ac.UserID
		if !authorized {
			var count int
			_ = h.pool.QueryRow(r.Context(), `
				SELECT COUNT(*) FROM (
					SELECT 1 FROM shops WHERE photo_id = $1 AND owner_id = $2
					UNION ALL
					SELECT 1 FROM products p JOIN shops s ON p.shop_id = s.id
					WHERE p.image_id = $1 AND s.owner_id = $2 AND p.deleted_at IS NULL
				) t`, mediaID, ac.UserID).Scan(&count)
			authorized = count > 0
		}
		if !authorized {
			httpx.Error(w, r, http.StatusNotFound, "not_found", "media not found", nil)
			return
		}
	}

	f, err := h.storage.Open(storageKey)
	if err != nil {
		httpx.Error(w, r, http.StatusNotFound, "not_found", "media file missing", nil)
		return
	}
	defer f.Close()

	w.Header().Set("Content-Type", mime)
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = io.Copy(w, f)
}
