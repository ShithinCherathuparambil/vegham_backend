package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

var db *pgxpool.Pool

func out(w http.ResponseWriter, s int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(s)
	json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, s int) { out(w, s, map[string]string{"error": http.StatusText(s)}) }
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if d.Decode(v) != nil {
		fail(w, 400)
		return false
	}
	return true
}
func hash(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func guard(role string, h func(http.ResponseWriter, *http.Request, int64)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		t := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		var id int64
		var actual string
		if t == "" || db.QueryRow(r.Context(), `SELECT u.id,u.role FROM sessions s JOIN users u ON u.id=s.user_id WHERE token_hash=$1 AND expires_at>now()`, hash(t)).Scan(&id, &actual) != nil {
			fail(w, 401)
			return
		}
		if actual != role {
			fail(w, 403)
			return
		}
		h(w, r, id)
	}
}
func rows(w http.ResponseWriter, r *http.Request, q string, args ...any) {
	var b []byte
	if e := db.QueryRow(r.Context(), q, args...).Scan(&b); e != nil {
		log.Print(e)
		fail(w, 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(b)
}
func main() {
	var e error
	db, e = pgxpool.New(context.Background(), os.Getenv("DATABASE_URL"))
	if e != nil {
		log.Fatal(e)
	}
	defer db.Close()
	if e = db.Ping(context.Background()); e != nil {
		log.Fatal(e)
	}
	p := os.Getenv("DEMO_PASSWORD")
	if len(p) < 12 {
		log.Fatal("DEMO_PASSWORD too short")
	}
	ph, _ := bcrypt.GenerateFromPassword([]byte(p), 12)
	for _, a := range []struct {
		email, role, name, status string
		active                    bool
	}{{"admin@example.test", "admin", "Administrator", "", false}, {"active@example.test", "owner", "Fresh Mart", "approved", true}, {"pending@example.test", "owner", "Daily Basket", "pending", false}, {"rejected@example.test", "owner", "Green Grocery", "rejected", false}, {"inactive@example.test", "owner", "Town Store", "approved", false}} {
		_, e = db.Exec(context.Background(), `INSERT INTO users(email,password_hash,role,name) VALUES($1,$2,$3,$4) ON CONFLICT(email) DO NOTHING`, a.email, string(ph), a.role, a.name)
		if e != nil {
			log.Fatal(e)
		}
		if a.role == "owner" {
			_, e = db.Exec(context.Background(), `INSERT INTO shops(owner_id,name,category,address,zone,status,active) SELECT id,$2,'Grocery','Sample address',1,$3,$4 FROM users WHERE email=$1 ON CONFLICT(owner_id) DO NOTHING`, a.email, a.name, a.status, a.active)
			if e != nil {
				log.Fatal(e)
			}
		}
	}
	m := http.NewServeMux()
	m.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		if db.Ping(r.Context()) != nil {
			fail(w, 503)
			return
		}
		out(w, 200, map[string]bool{"ok": true})
	})
	m.HandleFunc("POST /api/v1/auth/login", func(w http.ResponseWriter, r *http.Request) {
		var a struct{ Email, Password string }
		if !decode(w, r, &a) {
			return
		}
		var id int64
		var ph, role string
		if db.QueryRow(r.Context(), `SELECT id,password_hash,role FROM users WHERE email=$1`, strings.ToLower(strings.TrimSpace(a.Email))).Scan(&id, &ph, &role) != nil || bcrypt.CompareHashAndPassword([]byte(ph), []byte(a.Password)) != nil {
			fail(w, 401)
			return
		}
		b := make([]byte, 32)
		if _, e := rand.Read(b); e != nil {
			fail(w, 500)
			return
		}
		t := hex.EncodeToString(b)
		if _, e := db.Exec(r.Context(), `INSERT INTO sessions VALUES($1,$2,now()+interval '8 hours')`, hash(t), id); e != nil {
			fail(w, 500)
			return
		}
		out(w, 200, map[string]string{"access_token": t, "role": role})
	})
	m.HandleFunc("GET /api/v1/admin/dashboard", guard("admin", func(w http.ResponseWriter, r *http.Request, id int64) {
		rows(w, r, `SELECT json_build_object('total_shops',count(*),'active_shops',count(*) FILTER(WHERE active),'pending_shops',count(*) FILTER(WHERE status='pending'),'rejected_shops',count(*) FILTER(WHERE status='rejected'),'total_products',(SELECT count(*) FROM products)) FROM shops`)
	}))
	m.HandleFunc("GET /api/v1/admin/shops", guard("admin", func(w http.ResponseWriter, r *http.Request, id int64) {
		rows(w, r, `SELECT coalesce(json_agg(s),'[]') FROM (SELECT shops.*,users.email,users.name AS owner_name FROM shops JOIN users ON users.id=owner_id ORDER BY shops.id) s`)
	}))
	m.HandleFunc("GET /api/v1/admin/shops/{id}/products", guard("admin", func(w http.ResponseWriter, r *http.Request, id int64) {
		rows(w, r, `SELECT coalesce(json_agg(p),'[]') FROM products p WHERE shop_id=$1`, r.PathValue("id"))
	}))
	m.HandleFunc("PATCH /api/v1/admin/shops/{id}", guard("admin", func(w http.ResponseWriter, r *http.Request, id int64) {
		var a struct {
			Name, Category, Address, Status, Reason string
			Zone                                    int
			Active                                  bool
		}
		if !decode(w, r, &a) {
			return
		}
		if strings.TrimSpace(a.Name) == "" || a.Zone < 1 || a.Zone > 6 || a.Category == "" || a.Address == "" || a.Active && a.Status != "approved" || a.Status == "rejected" && strings.TrimSpace(a.Reason) == "" {
			fail(w, 400)
			return
		}
		tag, e := db.Exec(r.Context(), `UPDATE shops SET name=$1,category=$2,address=$3,zone=$4,status=$5,active=$6,reason=$7 WHERE id=$8`, a.Name, a.Category, a.Address, a.Zone, a.Status, a.Active, a.Reason, r.PathValue("id"))
		if e != nil {
			fail(w, 400)
			return
		}
		if tag.RowsAffected() == 0 {
			fail(w, 404)
			return
		}
		out(w, 200, map[string]bool{"ok": true})
	}))
	m.HandleFunc("GET /api/v1/owner/shop", guard("owner", func(w http.ResponseWriter, r *http.Request, id int64) {
		rows(w, r, `SELECT row_to_json(s) FROM shops s WHERE owner_id=$1`, id)
	}))
	m.HandleFunc("GET /api/v1/owner/products", guard("owner", func(w http.ResponseWriter, r *http.Request, id int64) {
		rows(w, r, `SELECT coalesce(json_agg(p),'[]') FROM products p JOIN shops s ON s.id=p.shop_id WHERE s.owner_id=$1 AND s.active`, id)
	}))
	srv := &http.Server{Addr: ":8080", Handler: m, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	log.Fatal(srv.ListenAndServe())
}
