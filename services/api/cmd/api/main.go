package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"vegham/api/internal/auth"
	"vegham/api/internal/catalog"
	"vegham/api/internal/dashboard"
	"vegham/api/internal/media"
	"vegham/api/internal/platform/config"
	"vegham/api/internal/platform/db"
	"vegham/api/internal/platform/security"
	"vegham/api/internal/platform/storage"
	"vegham/api/internal/products"
	"vegham/api/internal/shops"
	"vegham/api/internal/zones"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg, err := config.Load()
	if err != nil {
		logger.Error("config load failed", "error", err)
		os.Exit(1)
	}

	ctx := context.Background()
	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("database connection failed", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	st, err := storage.NewLocalStorage(cfg.UploadDir)
	if err != nil {
		logger.Error("storage init failed", "error", err)
		os.Exit(1)
	}

	jwtMgr := security.NewJWTManager(cfg.JWTSecret, cfg.JWTIssuer, cfg.JWTAudience, cfg.AccessTokenTTL)
	limiter := security.NewRateLimiter(60, 15)

	authH := auth.NewHandler(pool, jwtMgr, st, limiter, cfg.RefreshTokenTTL, cfg.MaxUploadBytes)
	catH := catalog.NewHandler(pool)
	dashH := dashboard.NewHandler(pool)
	shopH := shops.NewHandler(pool)
	prodH := products.NewHandler(pool)
	mediaH := media.NewHandler(pool, st, cfg.MaxUploadBytes)
	zoneH := zones.NewHandler(pool)

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("X-Frame-Options", "DENY")
			w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
			next.ServeHTTP(w, r)
		})
	})

	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	r.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		pingCtx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := pool.Ping(pingCtx); err != nil {
			http.Error(w, `{"status":"unavailable"}`, http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ready"}`))
	})

	if cfg.AppEnv != "production" {
		r.Get("/openapi.yaml", func(w http.ResponseWriter, r *http.Request) {
			http.ServeFile(w, r, "../../contracts/openapi.yaml")
		})
	}

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/catalog", catH.List)
		r.Get("/zones", prodH.AdminListZones)
		r.Post("/auth/registration-upload", authH.RegistrationUpload)
		r.Post("/auth/register", authH.Register)
		r.Post("/auth/login", authH.Login)
		r.Post("/auth/refresh", authH.Refresh)
		r.Post("/auth/logout", authH.Logout)

		r.Group(func(r chi.Router) {
			r.Use(auth.RequireAuth(jwtMgr, pool, true))
			r.Get("/auth/me", authH.Me)
			r.Post("/auth/change-password", authH.ChangePassword)
		})

		r.Group(func(r chi.Router) {
			r.Use(auth.RequireAuth(jwtMgr, pool, false))
			r.Post("/media", mediaH.Upload)
			r.Get("/media/{id}", mediaH.Get)

			r.Group(func(r chi.Router) {
				r.Use(auth.RequireRole("owner"))
				r.Get("/owner/shop", shopH.OwnerGet)
				r.Patch("/owner/shop", shopH.OwnerPatch)
				r.Post("/owner/shop/resubmit", shopH.OwnerResubmit)
				r.Get("/owner/products", prodH.OwnerList)
				r.Get("/owner/analytics", prodH.OwnerAnalytics)
				r.Post("/owner/products", prodH.OwnerCreate)
				r.Get("/owner/products/{id}", prodH.OwnerGet)
				r.Patch("/owner/products/{id}", prodH.OwnerPatch)
				r.Delete("/owner/products/{id}", prodH.OwnerDelete)
			})

			r.Group(func(r chi.Router) {
				r.Use(auth.RequireRole("admin"))
				r.Get("/admin/dashboard", dashH.GetMetrics)
				r.Get("/admin/categories", prodH.AdminListCategories)
				r.Post("/admin/categories", prodH.AdminCreateCategory)
				r.Patch("/admin/categories/{id}", prodH.AdminUpdateCategory)
				r.Delete("/admin/categories/{id}", prodH.AdminDeleteCategory)
				r.Get("/admin/zones", prodH.AdminListZones)
				r.Post("/admin/zones", prodH.AdminCreateZone)
				r.Patch("/admin/zones/{id}", prodH.AdminUpdateZone)
				r.Delete("/admin/zones/{id}", prodH.AdminDeleteZone)
				r.Get("/admin/shops", shopH.AdminList)
				r.Post("/admin/shops", shopH.AdminCreate)
				r.Get("/admin/shops/{id}", shopH.AdminGet)
				r.Patch("/admin/shops/{id}", shopH.AdminPatch)
				r.Post("/admin/shops/{id}/approval", shopH.AdminApproval)
				r.Post("/admin/shops/{id}/activation", shopH.AdminActivation)
				r.Get("/admin/shops/{id}/products", prodH.AdminListByShop)
				r.Post("/admin/shops/{id}/products", prodH.AdminCreateByShop)
				r.Patch("/admin/shops/{id}/products/{productId}", prodH.AdminPatchByShop)
				r.Delete("/admin/shops/{id}/products/{productId}", prodH.AdminDeleteByShop)
				r.Get("/admin/categories", catH.AdminListAll)
				r.Post("/admin/categories", catH.AdminCreate)
				r.Patch("/admin/categories/{id}", catH.AdminPatch)
				r.Delete("/admin/categories/{id}", catH.AdminDelete)
				r.Get("/admin/zones", zoneH.AdminList)
				r.Post("/admin/zones", zoneH.AdminCreate)
				r.Patch("/admin/zones/{id}", zoneH.AdminPatch)
				r.Delete("/admin/zones/{id}", zoneH.AdminDelete)
			})
		})
	})

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		logger.Info("starting api server", "addr", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
	logger.Info("api server stopped")
}
