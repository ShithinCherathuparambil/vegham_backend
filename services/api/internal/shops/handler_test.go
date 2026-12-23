package shops

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestAdminListReturnsZoneName(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://" + os.Getenv("USER") + "@localhost:5432/vegham?sslmode=disable"
	}
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Skipf("skipping DB integration test: %v", err)
	}
	defer pool.Close()
	if err := pool.Ping(context.Background()); err != nil {
		t.Skipf("skipping DB integration test: %v", err)
	}

	h := NewHandler(pool)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/shops?page=1&page_size=5", nil)
	rec := httptest.NewRecorder()
	h.AdminList(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp struct {
		Data []ShopDTO `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(resp.Data) == 0 {
		t.Fatalf("expected at least one seeded shop")
	}
	for _, s := range resp.Data {
		if s.ZoneName == "" {
			t.Fatalf("expected non-empty zone_name for shop %s (zone %d)", s.ID, s.Zone)
		}
	}
}
