package main

import (
	"database/sql"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	_ "github.com/jackc/pgx/v5/stdlib"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
	_ "time/tzdata"
)

//go:embed migrations/*.sql dist
var files embed.FS
var japan, _ = time.LoadLocation("Asia/Tokyo")

type app struct {
	db           *sql.DB
	origin, host string
	now          func() time.Time
}
type obj = map[string]any
type failure struct {
	status int
	code   string
	fields obj
}

func fail(n int, c string) { panic(failure{n, c, nil}) }
func check(e error) {
	if errors.Is(e, sql.ErrNoRows) {
		fail(404, "missing")
	}
	if e != nil {
		panic(e)
	}
}
func migrate(db *sql.DB) {
	t, e := db.Begin()
	check(e)
	defer t.Rollback()
	_, e = t.Exec("SELECT pg_advisory_xact_lock(604282); CREATE TABLE IF NOT EXISTS migrations(name text PRIMARY KEY)")
	check(e)
	names, e := fs.Glob(files, "migrations/*.sql")
	check(e)
	for _, name := range names {
		var done bool
		check(t.QueryRow("SELECT EXISTS(SELECT FROM migrations WHERE name=$1)", name).Scan(&done))
		if !done {
			b, e := files.ReadFile(name)
			check(e)
			_, e = t.Exec(string(b))
			check(e)
			_, e = t.Exec("INSERT INTO migrations VALUES($1)", name)
			check(e)
		}
	}
	check(t.Commit())
}
func main() {
	if len(os.Args) > 1 && os.Args[1] == "health" {
		r, e := http.Get("http://127.0.0.1:8080/api/health")
		if e != nil || r.StatusCode != 200 {
			os.Exit(1)
		}
		return
	}
	defer func() {
		if recover() != nil {
			log.Fatal("起動失敗。DB接続と移行を確認してください")
		}
	}()
	origin := os.Getenv("APP_ORIGIN")
	u, e := url.Parse(origin)
	check(e)
	if u.Hostname() == "" || origin != u.Scheme+"://"+u.Host || (u.Scheme != "http" && u.Scheme != "https") {
		panic("origin")
	}
	d := url.URL{Scheme: "postgres", Host: "db:5432", User: url.UserPassword(os.Getenv("POSTGRES_USER"), os.Getenv("POSTGRES_PASSWORD")), Path: "/" + os.Getenv("POSTGRES_DB"), RawQuery: "sslmode=disable&timezone=UTC&connect_timeout=5"}
	db, e := sql.Open("pgx", d.String())
	check(e)
	migrate(db)
	s := http.Server{Addr: ":8080", Handler: app{db, origin, u.Host, time.Now}, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 20 * time.Second}
	check(s.ListenAndServe())
}
func send(w http.ResponseWriter, n int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(n)
	if n != 204 {
		json.NewEncoder(w).Encode(v)
	}
}
func (a app) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	defer func() {
		if x := recover(); x != nil {
			f, ok := x.(failure)
			if !ok {
				f = failure{500, "internal", nil}
			}
			send(w, f.status, obj{"code": f.code, "fields": f.fields})
		}
	}()
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if r.Host != a.host && r.Host != "127.0.0.1:8080" && r.Host != "127.0.0.1:18080" {
		fail(403, "host")
	}
	p := r.URL.Path
	if p != "/api" && !strings.HasPrefix(p, "/api/") {
		if r.Method != "GET" {
			fail(405, "method")
		}
		sub, _ := fs.Sub(files, "dist")
		if _, err := fs.Stat(sub, strings.TrimPrefix(p, "/")); err != nil {
			r.URL.Path = "/"
		}
		http.FileServerFS(sub).ServeHTTP(w, r)
		return
	}
	if r.Method != "GET" && (len(r.Header.Values("Origin")) != 1 || r.Header.Get("Origin") != a.origin ||
		len(r.Header.Values("X-Reading-Plan")) != 1 || r.Header.Get("X-Reading-Plan") != "1") {
		fail(403, "origin")
	}
	if p == "/api/health" && r.Method == "GET" {
		if _, e := a.db.ExecContext(r.Context(), "SELECT b.id,b.title,b.author,b.wanted_on,b.reason,b.purchase_start,b.purchase_due,b.release_on,b.purchase_status,b.reading_status,b.total_pages,b.current_page,b.synopsis,b.review,b.finished_on,b.created_at,b.updated_at,b.version,f.id,f.book_id,f.page_no,f.scene,f.created_at,f.updated_at,f.version FROM books b,favorites f LIMIT 0"); e != nil {
			fail(503, "unready")
		}
		send(w, 200, obj{"ok": true})
		return
	}
	mux := http.NewServeMux()
	for _, route := range []string{"/api/books", "/api/books/{id}", "/api/books/{id}/favorites", "/api/books/{id}/favorites/{fid}"} {
		mux.HandleFunc(route, func(w http.ResponseWriter, r *http.Request) {
			now := a.now().In(japan)
			today := now.Format(time.DateOnly)
			w.Header().Set("X-Today", today)
			w.Header().Set("X-Refresh-Ms", fmt.Sprint(time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, japan).Sub(now).Milliseconds()+100))
			tx, e := a.db.BeginTx(r.Context(), nil)
			check(e)
			defer tx.Rollback()
			n, result := request{tx, r, today, r.PathValue("id"), r.PathValue("fid"), strings.Contains(route, "favorites")}.run()
			check(tx.Commit())
			send(w, n, result)
		})
	}
	mux.HandleFunc("/", func(http.ResponseWriter, *http.Request) { fail(404, "missing") })
	mux.ServeHTTP(w, r)
}
