package security

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestPasswordHashAndVerify(t *testing.T) {
	pw := "VeghamSecret!2026"
	hash, err := HashPassword(pw)
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}
	ok, err := VerifyPassword(pw, hash)
	if err != nil || !ok {
		t.Fatalf("VerifyPassword failed: ok=%v err=%v", ok, err)
	}
	ok, _ = VerifyPassword("WrongPassword!2026", hash)
	if ok {
		t.Fatalf("expected wrong password to fail verification")
	}
}

func TestJWTIssueAndVerify(t *testing.T) {
	mgr := NewJWTManager("super-secret-key-at-least-32-chars-long", "vegham-api", "vegham-clients", 10*time.Minute)
	uid := uuid.New()
	tok, exp, err := mgr.IssueAccessToken(uid, "admin")
	if err != nil || tok == "" || exp != 600 {
		t.Fatalf("IssueAccessToken failed: err=%v exp=%d", err, exp)
	}
	claims, err := mgr.VerifyAccessToken(tok)
	if err != nil {
		t.Fatalf("VerifyAccessToken failed: %v", err)
	}
	if claims.UserID != uid.String() || claims.Role != "admin" {
		t.Fatalf("unexpected claims: %+v", claims)
	}
}

func TestRateLimiter(t *testing.T) {
	rl := NewRateLimiter(60, 2)
	if !rl.Allow("127.0.0.1") || !rl.Allow("127.0.0.1") {
		t.Fatalf("expected first two requests to be allowed")
	}
	if rl.Allow("127.0.0.1") {
		t.Fatalf("expected third request to be rate limited")
	}
}
