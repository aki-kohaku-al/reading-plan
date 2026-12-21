package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestDates(t *testing.T) {
	d := "2026-12-17"
	for _, c := range [][3]string{{"2026-12-10", "2026-12-16", "overdue"}, {d, d, "today"}, {d, "", "available"}, {"2026-12-18", "", "upcoming"}, {"", "", "unset"}, {"", "2026-12-18", "available"}, {"", d, "today"}} {
		if bucket(obj{"purchase_start": c[0], "purchase_due": c[1]}, d) != c[2] {
			t.Fatal(c)
		}
	}
	for _, c := range []struct{ stamp, want string }{{"2026-01-31T14:59:59Z", "today"}, {"2026-01-31T15:00:00Z", "overdue"}} {
		now, _ := time.Parse(time.RFC3339, c.stamp)
		if bucket(obj{"purchase_due": "2026-01-31"}, now.In(japan).Format(time.DateOnly)) != c.want {
			t.Fatal(c)
		}
	}
}
func TestDB(t *testing.T) {
	if os.Getenv("RP_TEMP") != "1" {
		t.Skip("専用クラスタで実行")
	}
	db, e := sql.Open("pgx", "dbname=rp_test timezone=UTC")
	check(e)
	defer db.Close()
	probe := func(code int) {
		w := httptest.NewRecorder()
		app{db, "http://local", "local", time.Now}.ServeHTTP(w, httptest.NewRequest("GET", "http://local/api/health", nil))
		if w.Code != code {
			t.Fatal(w.Code)
		}
	}
	probe(503)
	migrate(db)
	migrate(db)
	probe(200)
	now := time.Date(2026, 12, 17, 23, 59, 59, 0, japan)
	a := app{db, "http://local", "local", func() time.Time { return now }}
	call := func(m, path string, data any, version any, status int) obj {
		t.Helper()
		s, _ := json.Marshal(data)
		if data == nil {
			s = nil
		}
		if raw, ok := data.(string); ok {
			s = []byte(raw)
		}
		r := httptest.NewRequest(m, "http://local/api/books"+path, strings.NewReader(string(s)))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", "http://local")
		r.Header.Set("X-Reading-Plan", "1")
		if version != nil {
			r.Header.Set("If-Match", fmt.Sprintf("\"%v\"", version))
		}
		w := httptest.NewRecorder()
		a.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("%s %s %d %s", m, path, w.Code, w.Body.String())
		}
		if status == 204 {
			return nil
		}
		return decode(w.Body.Bytes())
	}
	get := func(p string) obj { return call("GET", p, nil, nil, 200) }
	add := func(v obj) obj { return call("POST", "", v, nil, 201) }
	edit := func(b obj, status int) obj {
		v := obj{}
		for _, k := range books {
			v[k] = b[k]
		}
		return call("PUT", "/"+str(b["id"]), v, b["version"], status)
	}
	for _, origin := range []string{"http://other", "http://local"} {
		r := httptest.NewRequest("POST", "http://local/api/books", nil)
		r.Header.Set("Origin", origin)
		if origin != "http://local" {
			r.Header.Set("X-Reading-Plan", "1")
		}
		w := httptest.NewRecorder()
		a.ServeHTTP(w, r)
		if w.Code != 403 {
			t.Fatal(w.Code)
		}
	}
	for _, tc := range []struct {
		header string
		status int
	}{
		{"Origin", 403}, {"X-Reading-Plan", 403}, {"Content-Type", 415}, {"If-Match", 400},
	} {
		r := httptest.NewRequest("PUT", "http://local/api/books/1", nil)
		r.Header.Set("Origin", "http://local")
		r.Header.Set("X-Reading-Plan", "1")
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("If-Match", `"1"`)
		r.Header.Add(tc.header, "invalid")
		w := httptest.NewRecorder()
		a.ServeHTTP(w, r)
		if w.Code != tc.status {
			t.Errorf("%s: got %d, want %d", tc.header, w.Code, tc.status)
		}
	}
	call("POST", "", "{", nil, 400)
	call("POST", "", obj{"title": "　 "}, nil, 422)
	call("POST", "", obj{"title": "逆", "purchase_start": "2026-12-17", "purchase_due": "2026-12-01"}, nil, 422)
	call("GET", "?bucket=today&purchase_status=owned", nil, nil, 400)
	call("GET", "?limit=101", nil, nil, 400)
	call("POST", "", obj{"title": "本", "id": 1}, nil, 400)
	call("POST", "", strings.Repeat("x", 1048577), nil, 413)
	call("POST", "", obj{"title": "本", "wanted_on": "2026-12-18"}, nil, 422)
	call("DELETE", "/1", nil, nil, 428)
	b := add(obj{"title": " 本 "})
	if b["bucket"] != "unset" || b["title"] != "本" {
		t.Fatal(b)
	}
	b["reason"] = "理由%_Ab"
	b["wanted_on"] = "2025-05-05"
	b["purchase_due"] = "2026-12-17"
	b["release_on"] = "2027-01-01"
	old := b
	b = edit(b, 200)
	edit(old, 412)
	if b["is_unreleased"] != true || b["bucket"] != "today" {
		t.Fatal(b)
	}
	now = now.Add(time.Second)
	if get("/1")["bucket"] != "overdue" {
		t.Fatal()
	}
	now = now.Add(-time.Second)
	b["purchase_status"] = "owned"
	b = edit(b, 200)
	if b["reading_status"] != "unread" || get("?purchase_status=wish")["total"] != 0.0 {
		t.Fatal()
	}
	b["purchase_status"] = "wish"
	b = edit(b, 200)
	if b["bucket"] != "today" || b["wanted_on"] != "2025-05-05" {
		t.Fatal()
	}
	for i := 0; i < 32; i++ {
		if add(obj{"title": "候補", "release_on": "2020-01-01"})["is_unreleased"] != false {
			t.Fatal()
		}
	}
	for _, q := range []string{"理由", "%25", "_ab"} {
		if get("?q=" + q)["total"] != 1.0 {
			t.Fatal(q)
		}
	}
	if len(get("?offset=30")["items"].([]any)) != 3 {
		t.Fatal()
	}
	add(obj{"title": "過", "purchase_due": "2026-12-16"})
	add(obj{"title": "可", "purchase_start": "2026-12-17"})
	add(obj{"title": "前", "purchase_start": "2026-12-18"})
	l := get("?purchase_status=wish&limit=5")
	for i, v := range l["items"].([]any) {
		if v.(obj)["bucket"] != buckets[i] {
			t.Fatal(l)
		}
	}
	if get("?bucket=today")["counts"].(obj)["unset"] != 32.0 {
		t.Fatal()
	}
	filtered := get("?q=候補&bucket=today&limit=1")
	if filtered["total"] != 0.0 || filtered["counts"].(obj)["unset"] != 32.0 || filtered["counts"].(obj)["today"] != 0.0 {
		t.Fatal(filtered)
	}
	b["reading_status"] = "reading"
	b["current_page"] = 123
	b = edit(b, 200)
	b["total_pages"] = 300
	b = edit(b, 200)
	b["current_page"] = 301
	edit(b, 422)
	b["current_page"] = 123
	b["reading_status"] = "finished"
	b["finished_on"] = "2026-12-17"
	b = edit(b, 200)
	if b["current_page"] != 300.0 {
		t.Fatal()
	}
	b["finished_on"] = "2026-12-16"
	b = edit(b, 200)
	b["reading_status"] = "paused"
	b["finished_on"] = nil
	b = edit(b, 200)
	path := "/1/favorites"
	for _, f := range []obj{{"page_no": 250}, {"scene": "海"}, {"page_no": 2, "scene": "朝"}} {
		call("POST", path, f, nil, 201)
	}
	call("POST", path, obj{}, nil, 422)
	call("POST", path, obj{"page_no": 301}, nil, 422)
	call("PUT", path+"/2", obj{"page_no": nil, "scene": "山"}, 1, 200)
	call("DELETE", path+"/2", nil, 1, 412)
	call("PUT", "/2/favorites/2", obj{"page_no": nil, "scene": "別の親"}, 2, 404)
	edit(b, 412)
	call("DELETE", "/2/favorites/2", nil, 2, 404)
	call("DELETE", path+"/2", nil, 2, 204)
	if get(path)["total"] != 2.0 {
		t.Fatal()
	}
	b = get("/1")
	b["current_page"] = 0
	b["total_pages"] = 200
	edit(b, 422)
	call("DELETE", "/1", nil, b["version"], 204)
	var n int
	check(db.QueryRow("select count(*) from favorites").Scan(&n))
	if n != 0 {
		t.Fatal()
	}
	if os.Getenv("RP_UI") == "1" {
		s := httptest.NewUnstartedServer(nil)
		a.host = s.Listener.Addr().String()
		a.origin = "http://" + a.host
		s.Config.Handler = a
		s.Start()
		defer s.Close()
		cmd := exec.Command("node", "../frontend/test.mjs", s.URL)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		check(cmd.Run())
	}
}

func TestWishOrder(t *testing.T) {
	items := []obj{
		{"id": "2", "bucket": "available", "purchase_due": "2026-12-22"},
		{"id": "3", "bucket": "available", "purchase_due": "2026-12-22", "purchase_start": "2026-12-16"},
		{"id": "11", "bucket": "available", "purchase_due": "2026-12-22", "purchase_start": "2026-12-16"},
		{"id": "5", "bucket": "available", "purchase_due": "2026-12-21"},
		{"id": "1", "bucket": "available", "purchase_start": "2026-12-16"},
	}
	slices.SortFunc(items, compare)
	for i, want := range []string{"5", "11", "3", "2", "1"} {
		if items[i]["id"] != want {
			t.Fatal(items)
		}
	}
}
