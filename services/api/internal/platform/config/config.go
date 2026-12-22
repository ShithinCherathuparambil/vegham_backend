package config

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	AppEnv             string
	HTTPAddr           string
	DatabaseURL        string
	MigrationDBURL     string
	JWTSecret          string
	JWTIssuer          string
	JWTAudience        string
	AccessTokenTTL     time.Duration
	RefreshTokenTTL    time.Duration
	UploadDir          string
	MaxUploadBytes     int64
	CORSAllowedOrigins []string
	DemoSeedEnabled    bool
}

func Load() (Config, error) {
	cfg := Config{
		AppEnv:          getEnv("APP_ENV", "development"),
		HTTPAddr:        getEnv("HTTP_ADDR", "0.0.0.0:8080"),
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		MigrationDBURL:  os.Getenv("MIGRATION_DATABASE_URL"),
		JWTSecret:       os.Getenv("JWT_SECRET"),
		JWTIssuer:       getEnv("JWT_ISSUER", "vegham-api"),
		JWTAudience:     getEnv("JWT_AUDIENCE", "vegham-clients"),
		UploadDir:       getEnv("UPLOAD_DIR", "/var/lib/vegham/uploads"),
		DemoSeedEnabled: getEnv("DEMO_SEED_ENABLED", "false") == "true",
	}

	if cfg.DatabaseURL == "" {
		return cfg, errors.New("DATABASE_URL is required")
	}
	if len(cfg.JWTSecret) < 32 {
		return cfg, errors.New("JWT_SECRET must be at least 32 characters")
	}
	if cfg.AppEnv == "production" && cfg.DemoSeedEnabled {
		return cfg, errors.New("DEMO_SEED_ENABLED cannot be true in production")
	}

	accessTTL, err := time.ParseDuration(getEnv("ACCESS_TOKEN_TTL", "10m"))
	if err != nil {
		return cfg, errors.New("invalid ACCESS_TOKEN_TTL")
	}
	cfg.AccessTokenTTL = accessTTL

	refreshTTL, err := time.ParseDuration(getEnv("REFRESH_TOKEN_TTL", "168h"))
	if err != nil {
		return cfg, errors.New("invalid REFRESH_TOKEN_TTL")
	}
	cfg.RefreshTokenTTL = refreshTTL

	maxBytes, err := strconv.ParseInt(getEnv("MAX_UPLOAD_BYTES", "5242880"), 10, 64)
	if err != nil || maxBytes <= 0 {
		return cfg, errors.New("invalid MAX_UPLOAD_BYTES")
	}
	cfg.MaxUploadBytes = maxBytes

	origins := getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:3000")
	for _, o := range strings.Split(origins, ",") {
		trimmed := strings.TrimSpace(o)
		if trimmed != "" {
			cfg.CORSAllowedOrigins = append(cfg.CORSAllowedOrigins, trimmed)
		}
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
