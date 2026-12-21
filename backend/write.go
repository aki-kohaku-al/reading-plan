package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

var books = strings.Fields("title author reason wanted_on purchase_start purchase_due release_on purchase_status reading_status total_pages current_page synopsis review finished_on")
var favorites = []string{"page_no", "scene"}

func invalid(k, msg string) { panic(failure{422, "validation", obj{k: msg}}) }
func integer(v any) int     { i, _ := v.(int); return i }
func (x request) input(cols []string) obj {
	typ, _, e := mime.ParseMediaType(x.r.Header.Get("Content-Type"))
	if e != nil || typ != "application/json" || len(x.r.Header.Values("Content-Type")) != 1 {
		fail(415, "media")
	}
	b, e := io.ReadAll(io.LimitReader(x.r.Body, 1<<20+1))
	if len(b) > 1<<20 {
		fail(413, "size")
	}
	var v obj
	if e != nil || !utf8.Valid(b) || json.Unmarshal(b, &v) != nil || v == nil {
		fail(400, "json")
	}
	for k := range v {
		if !slices.Contains(cols, k) {
			fail(400, "column")
		}
	}
	for _, k := range cols {
		val, ok := v[k]
		if !ok {
			if x.r.Method == "PUT" {
				fail(400, "incomplete")
			}
			val = obj{"purchase_status": "wish", "reading_status": "unread", "current_page": float64(0)}[k]
			v[k] = val
		}
		s := str(val)
		switch k {
		case "total_pages", "current_page", "page_no":
			if val == nil && k != "current_page" {
				continue
			}
			n, yes := val.(float64)
			if !yes || n != float64(int(n)) || n > 2147483647 || n < 0 || k != "current_page" && n == 0 {
				invalid(k, "ページ数の範囲を確認してください")
			}
			v[k] = int(n)
		case "purchase_status", "reading_status":
			if !slices.Contains(map[string][]string{"purchase_status": purchases, "reading_status": readings}[k], s) {
				invalid(k, "状態を選択してください")
			}
		case "wanted_on", "purchase_start", "purchase_due", "release_on", "finished_on":
			if val == nil || val == "" {
				v[k] = nil
				continue
			}
			if _, e := time.Parse(time.DateOnly, s); e != nil || s < "0001-01-01" {
				invalid(k, "正しい日付を指定してください")
			}
			if (k == "wanted_on" || k == "finished_on") && s > x.today {
				invalid(k, "今日以前の日付を指定してください")
			}
		default:
			if val != nil && val != s || strings.ContainsRune(s, 0) {
				invalid(k, "文字列を確認してください")
			}
			size := map[string]int{"title": 300, "author": 300, "reason": 5000, "scene": 5000, "synopsis": 20000, "review": 20000}[k]
			if k == "title" {
				s = strings.TrimSpace(s)
				v[k] = s
				if s == "" {
					invalid(k, "書名を入力してください")
				}
			}
			if strings.TrimSpace(s) == "" {
				v[k] = nil
			} else if utf8.RuneCountInString(s) > size {
				invalid(k, fmt.Sprintf("%d字以内にしてください", size))
			}
		}
	}
	if x.child {
		if v["page_no"] == nil && v["scene"] == nil {
			invalid("scene", "ページかシーンを入力してください")
		}
		return v
	}
	if d := str(v["purchase_due"]); d != "" && d < str(v["purchase_start"]) {
		invalid("purchase_due", "購入期限は開始日以降にしてください")
	}
	total := integer(v["total_pages"])
	if total > 0 && integer(v["current_page"]) > total {
		invalid("current_page", "既読ページが総数を超えています")
	}
	if v["reading_status"] == "finished" {
		if total > 0 {
			v["current_page"] = total
		}
	} else if v["finished_on"] != nil {
		invalid("finished_on", "読了時のみ指定できます")
	}
	if v["reading_status"] == "unread" && v["current_page"] != 0 {
		invalid("current_page", "未読の既読ページは0です")
	}
	return v
}
func (x request) run() (int, any) {
	r := x.r
	m := r.Method
	for _, id := range []string{x.id, x.fid} {
		if id != "" {
			number(id, 1, 1<<63-1)
		}
	}
	single := x.id != "" && !x.child || x.fid != ""
	q, e := url.ParseQuery(r.URL.RawQuery)
	if e != nil || len(q) > 0 && (single || m != "GET") || strings.ContainsRune(q.Get("q"), 0) || !utf8.ValidString(q.Get("q")) {
		fail(400, "query")
	}
	if m == "GET" {
		if !single {
			return 200, x.list(q)
		}
		if x.child {
			fail(405, "method")
		}
		return 200, x.one()
	}
	if single && m != "PUT" && m != "DELETE" || !single && m != "POST" {
		fail(405, "method")
	}
	tag := r.Header.Get("If-Match")
	if single && tag == "" {
		fail(428, "required")
	}
	if single && len(r.Header.Values("If-Match")) != 1 {
		fail(400, "version")
	}
	cols, table, target := books, "books", &x.id
	if x.child {
		cols, table, target = favorites, "favorites", &x.fid
	}
	var version int64
	var pages sql.NullInt64
	// 入力待ちの間に親行をロックしない。
	var v obj
	if m != "DELETE" {
		v = x.input(cols)
	} else {
		n, err := io.Copy(io.Discard, io.LimitReader(r.Body, 1<<20+1))
		if n > 1<<20 {
			fail(413, "size")
		}
		if err != nil || n != 0 {
			fail(400, "body")
		}
	}
	if x.id != "" {
		check(x.QueryRow("SELECT version,total_pages FROM books WHERE id=$1 FOR UPDATE", x.id).Scan(&version, &pages))
		if x.fid != "" {
			check(x.QueryRow("SELECT version FROM favorites WHERE book_id=$1 AND id=$2 FOR UPDATE", x.id, x.fid).Scan(&version))
		}
		if single && tag != strconv.Quote(fmt.Sprint(version)) {
			fail(412, "conflict")
		}
	}
	const bump = "version=version+1,updated_at=clock_timestamp()"
	if m == "DELETE" {

		_, e = x.Exec("DELETE FROM "+table+" WHERE id=$1", *target)
		check(e)
	} else {

		if x.child && pages.Valid && integer(v["page_no"]) > int(pages.Int64) {
			invalid("page_no", "総ページ数を超えています")
		}
		if !x.child && single && v["total_pages"] != nil {
			var page int
			check(x.QueryRow("SELECT coalesce(max(page_no),0) FROM favorites WHERE book_id=$1", x.id).Scan(&page))
			if page > integer(v["total_pages"]) {
				invalid("total_pages", fmt.Sprintf("お気に入りに%dページがあります", page))
			}
		}
		if x.child && !single {
			cols = []string{"page_no", "scene", "book_id"}
			v["book_id"] = x.id
		}
		args := []any{}
		params := []string{}
		for i, k := range cols {
			args = append(args, v[k])
			params = append(params, fmt.Sprintf("$%d", i+1))
		}
		names, values := strings.Join(cols, ","), strings.Join(params, ",")
		if single {
			_, e = x.Exec(fmt.Sprintf("UPDATE %s SET (%s)=(%s),%s WHERE id=$%d", table, names, values, bump, len(args)+1), append(args, *target)...)
			check(e)
		} else {
			check(x.QueryRow("INSERT INTO "+table+" ("+names+") VALUES ("+values+") RETURNING id", args...).Scan(target))
		}
	}
	if x.child {
		_, e = x.Exec("UPDATE books SET "+bump+" WHERE id=$1", x.id)
		check(e)
	}
	if m == "DELETE" {
		return 204, nil
	}
	if single {
		return 200, x.one()
	}
	return 201, x.one()
}
