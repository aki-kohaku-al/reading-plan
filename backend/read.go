package main

import (
	"cmp"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

type request struct {
	*sql.Tx
	r              *http.Request
	today, id, fid string
	child          bool
}

var purchases = []string{"wish", "owned", "skip"}
var readings = []string{"unread", "reading", "finished", "paused"}
var buckets = []string{"overdue", "today", "available", "upcoming", "unset"}

func str(v any) string { s, _ := v.(string); return s }
func bucket(b obj, d string) string {
	s, e := str(b["purchase_start"]), str(b["purchase_due"])
	switch {
	case e != "" && e < d:
		return "overdue"
	case e == d:
		return "today"
	case s > d:
		return "upcoming"
	case s == "" && e == "":
		return "unset"
	default:
		return "available"
	}
}
func decode(data []byte) obj { var b obj; check(json.Unmarshal(data, &b)); return b }
func decorate(b obj, d string) {
	b["is_unreleased"] = str(b["release_on"]) > d
	b["bucket"] = nil
	if b["purchase_status"] == "wish" {
		b["bucket"] = bucket(b, d)
	}
}

const bookJSON = "to_jsonb(b)||jsonb_build_object('id',b.id::text)"
const favJSON = "to_jsonb(f)||jsonb_build_object('id',f.id::text,'book_id',f.book_id::text)"

func (x request) one() obj {
	var data []byte
	if x.child {
		check(x.QueryRow("SELECT "+favJSON+" FROM favorites f WHERE book_id=$1 AND id=$2", x.id, x.fid).Scan(&data))
		return decode(data)
	}
	check(x.QueryRow("SELECT "+bookJSON+"||jsonb_build_object('favorite_count',(SELECT count(*) FROM favorites WHERE book_id=b.id)) FROM books b WHERE id=$1", x.id).Scan(&data))
	b := decode(data)
	decorate(b, x.today)
	return b
}
func number(s string, min, max int) int {
	n, e := strconv.ParseInt(s, 10, 64)
	if e != nil || int(n) < min || int(n) > max || strings.HasPrefix(s, "+") {
		fail(400, "number")
	}
	return int(n)
}
func compare(a, b obj) int {
	if c := cmp.Compare(slices.Index(buckets, str(a["bucket"])), slices.Index(buckets, str(b["bucket"]))); c != 0 {
		return c
	}
	for _, k := range []string{"purchase_due", "purchase_start"} {
		if c := strings.Compare(cmp.Or(str(a[k]), "~"), cmp.Or(str(b[k]), "~")); c != 0 {
			return c
		}
	}
	return cmp.Compare(number(str(b["id"]), 1, 1<<63-1), number(str(a["id"]), 1, 1<<63-1))
}
func (x request) list(q url.Values) obj {
	limit, off := 30, 0
	for k, v := range q {
		if len(v) != 1 {
			fail(400, "query")
		}
		switch k {
		case "offset":
			off = number(v[0], 0, 1<<63-1)
		case "limit":
			limit = number(v[0], 1, 100)
		default:
			if x.child || k != "q" && !slices.Contains(map[string][]string{"bucket": buckets, "purchase_status": purchases, "reading_status": readings}[k], v[0]) {
				fail(400, "query")
			}
		}
	}
	if x.child {
		var count int
		check(x.QueryRow("SELECT (SELECT count(*) FROM favorites WHERE book_id=b.id) FROM books b WHERE id=$1", x.id).Scan(&count))
		rows, e := x.Query("SELECT "+favJSON+" FROM favorites f WHERE book_id=$1 ORDER BY page_no,id LIMIT $2 OFFSET $3", x.id, limit, off)
		check(e)
		defer rows.Close()
		items := []obj{}
		for rows.Next() {
			var data []byte
			check(rows.Scan(&data))
			items = append(items, decode(data))
		}
		check(rows.Err())
		return obj{"items": items, "total": count}
	}
	p, r, k := q.Get("purchase_status"), q.Get("reading_status"), q.Get("bucket")
	if k != "" {
		if p != "" && p != "wish" {
			fail(400, "bucket")
		}
		p = "wish"
	}
	rows, e := x.Query("SELECT "+bookJSON+` FROM books b WHERE ($1='' OR purchase_status=$1) AND ($2='' OR reading_status=$2) AND
 (strpos(lower(title),lower($3))>0 OR strpos(lower(author),lower($3))>0 OR strpos(lower(reason),lower($3))>0) ORDER BY updated_at DESC,id DESC`, p, r, q.Get("q"))
	check(e)
	defer rows.Close()
	items := []obj{}
	counts := map[string]int{}
	for _, s := range buckets {
		counts[s] = 0
	}
	for rows.Next() {
		var data []byte
		check(rows.Scan(&data))
		b := decode(data)
		decorate(b, x.today)
		if s := str(b["bucket"]); s != "" {
			counts[s]++
		}
		if k == "" || b["bucket"] == k {
			items = append(items, b)
		}
	}
	check(rows.Err())
	if p == "wish" {
		slices.SortFunc(items, compare)
	}
	n := len(items)
	off = min(n, off)
	return obj{"items": items[off : off+min(n-off, limit)], "total": n, "counts": counts, "today": x.today}
}
