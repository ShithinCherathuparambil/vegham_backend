package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"vegham/api/internal/platform/security"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if os.Getenv("APP_ENV") == "production" || os.Getenv("DEMO_SEED_ENABLED") != "true" {
		logger.Info("demo seed disabled")
		return
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		logger.Error("DATABASE_URL is required")
		os.Exit(1)
	}
	adminPass := os.Getenv("DEMO_ADMIN_PASSWORD")
	ownerPass := os.Getenv("DEMO_OWNER_PASSWORD")
	if adminPass == "" {
		adminPass = "VeghamAdmin!2026"
	}
	if ownerPass == "" {
		ownerPass = "VeghamOwner!2026"
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		logger.Error("db connect failed", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	// Seed categories
	shopCats := []string{"Grocery", "Fruits & Vegetables", "Bakery", "Dairy", "Pharmacy"}
	prodCats := []string{"Fresh Produce", "Beverages", "Snacks", "Grains & Pulses", "Dairy & Eggs"}
	var firstShopCatID, firstProdCatID uuid.UUID

	for i, name := range shopCats {
		var id uuid.UUID
		err := pool.QueryRow(ctx,
			`INSERT INTO categories (kind, name) VALUES ('shop', $1)
			 ON CONFLICT (kind, name) DO UPDATE SET name = EXCLUDED.name RETURNING id`, name,
		).Scan(&id)
		if err == nil && i == 0 {
			firstShopCatID = id
		}
	}
	for i, name := range prodCats {
		var id uuid.UUID
		err := pool.QueryRow(ctx,
			`INSERT INTO categories (kind, name) VALUES ('product', $1)
			 ON CONFLICT (kind, name) DO UPDATE SET name = EXCLUDED.name RETURNING id`, name,
		).Scan(&id)
		if err == nil && i == 0 {
			firstProdCatID = id
		}
	}

	adminHash, _ := security.HashPassword(adminPass)
	ownerHash, _ := security.HashPassword(ownerPass)

	// Admin user
	_, _ = pool.Exec(ctx,
		`INSERT INTO users (email, phone, name, password_hash, role, enabled, must_change_password)
		 VALUES ('admin@vegham.com', '9000000000', 'Vegham Admin', $1, 'admin', TRUE, FALSE)
		 ON CONFLICT (LOWER(TRIM(email))) DO NOTHING`, adminHash)

	type seedShop struct {
		email  string
		name   string
		shop   string
		zone   int
		status string
		active bool
		reason *string
	}
	rejReason := "Shopfront photo is blurry; please upload a clear photo."
	shopsToSeed := []seedShop{
		{"owner@vegham.com", "Asha Nair", "Green Valley Grocers", 1, "approved", true, nil},
		{"pending@vegham.com", "Rahul Menon", "Kondotty Fresh Mart", 2, "pending", false, nil},
		{"rejected@vegham.com", "Fathima K", "Malabar Organics", 3, "rejected", false, &rejReason},
		{"inowner@vegham.com", "Suresh Babu", "Calicut Daily Needs", 4, "approved", false, nil},
		{"active2@vegham.com", "Nikhil Raj", "Feroke Superstore", 5, "approved", true, nil},
	}

	for _, s := range shopsToSeed {
		var ownerID uuid.UUID
		err := pool.QueryRow(ctx,
			`INSERT INTO users (email, phone, name, password_hash, role, enabled, must_change_password)
			 VALUES ($1, '9000000001', $2, $3, 'owner', TRUE, FALSE)
			 ON CONFLICT (LOWER(TRIM(email))) DO UPDATE SET name = EXCLUDED.name RETURNING id`,
			s.email, s.name, ownerHash,
		).Scan(&ownerID)
		if err != nil {
			continue
		}
		var shopID uuid.UUID
		err = pool.QueryRow(ctx,
			`INSERT INTO shops (owner_id, name, category_id, address, zone, latitude, longitude, approval_status, is_active, rejection_reason)
			 VALUES ($1, $2, $3, 'Main Road, Kondotty', $4, 11.145, 75.964, $5, $6, $7)
			 ON CONFLICT (owner_id) DO NOTHING RETURNING id`,
			ownerID, s.shop, firstShopCatID, s.zone, s.status, s.active, s.reason,
		).Scan(&shopID)
		if err == nil && s.email == "owner@vegham.com" {
			_, _ = pool.Exec(ctx,
				`INSERT INTO products (shop_id, category_id, name, selling_price_minor, offer_price_minor, unit, quantity, description, manual_available)
				 VALUES
				 ($1, $2, 'Organic Tomatoes', 6000, 5200, 'kg', 25.500, 'Farm fresh tomatoes', TRUE),
				 ($1, $2, 'Red Onions', 4500, NULL, 'kg', 40.000, 'Nashik red onions', TRUE),
				 ($1, $2, 'Coconut', 3500, 3000, 'piece', 15.000, 'Mature coconuts', TRUE)`,
				shopID, firstProdCatID,
			)
		}
	}

	logger.Info("demo seed completed")
}
