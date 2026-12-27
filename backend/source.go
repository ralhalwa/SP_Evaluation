package main

import (
	"bytes"

	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"strings"

	"time"
)

type Row = map[string]any

func obj(x any) Row    { v, _ := x.(Row); return v }
func str(x any) string { v, _ := x.(string); return v }
func num(x any) int    { v, _ := x.(float64); return int(v) }
func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

var school = env("SCHOOL_LINK", "https://learn.reboot01.com")
var client = &http.Client{Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
var failed = fmt.Errorf("source unavailable")

func request(endpoint, header, value string, data []byte) ([]byte, int) {
	method := "GET"
	if data != nil {
		method = "POST"
	}
	req, e := http.NewRequest(method, endpoint, bytes.NewReader(data))
	if e != nil {
		return nil, 0
	}
	if header != "" {
		req.Header.Set(header, value)
	}
	req.Header.Set("Content-Type", "application/json")
	res, e := client.Do(req)
	if e != nil {
		return nil, 0
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(res.Body, 16<<20))
	return b, res.StatusCode
}
func (s *session) fetch(q string, id int, refresh bool) ([]Row, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := fmt.Sprint(q, id)
	if c := s.cache[key]; !refresh && time.Now().Before(c.until) {
		return c.rows, nil
	}
	all := []Row{}
	field := "event_user"
	if q == events {
		field = "event"
	}
	for offset := 0; ; offset += 100 {
		variables := Row{"offset": offset}
		if q == people {
			variables["Piscine"] = id
		}
		body, _ := json.Marshal(Row{"query": q, "variables": variables})
		var result struct {
			Data   map[string][]Row
			Errors []Row
		}
		b, status := request(env("GRAPHQL_ENDPOINT", school+"/api/graphql-engine/v1/graphql"), "Authorization", "Bearer "+s.token, body)
		if status != 200 || json.Unmarshal(b, &result) != nil || len(result.Errors) > 0 {
			return nil, failed
		}
		rows := result.Data[field]
		if rows == nil {
			return nil, failed
		}
		all = append(all, rows...)
		if len(rows) < 100 {
			break
		}
	}
	s.cache[key] = entry{time.Now().Add(3 * time.Minute), all}
	return all, nil
}
func profile(r Row, start string, selected map[string]bool) Row {
	u := obj(r["user"])
	login := str(u["login"])
	xp := num(obj(obj(obj(u["xp"])["aggregate"])["sum"])["amount"])
	p := Row{"xp": xp, "login": login, "name": strings.TrimSpace(str(u["firstName"]) + " " + str(u["lastName"])), "level": r["level"], "selected": selected[login], "university": u["university"], "qualification": u["qualification"], "degree": u["degree"]}
	for _, k := range []string{"cp1", "cp2", "cp3"} {
		p[k] = num(obj(obj(u[strings.ToUpper(k)])["aggregate"])["count"])
	}
	if a, ok := u["LastEx"].([]any); ok && len(a) > 0 {
		if s := str(obj(a[0])["path"]); s != "" {
			p["activityPath"] = path.Base(s)
		}
	}
	if a, ok := u["LastSubmit"].([]any); ok && len(a) > 0 {
		p["activityTime"] = obj(a[0])["createdAt"]
	}
	parse := func(s string) time.Time {
		if len(s) > 10 {
			s = s[:10]
		}
		t, _ := time.Parse("2006-01-02", s)
		return t
	}
	birth, date := parse(str(u["dateOfBirth"])), parse(start)
	if !birth.IsZero() && !date.Before(birth) {
		age := date.Year() - birth.Year()
		if birth.AddDate(age, 0, 0).After(date) {
			age--
		}
		p["age"] = age
	}
	return p
}
func timeline(ps []Row) {
	base, key := os.Getenv("TIMELINE_URL"), os.Getenv("TIMELINE_KEY")
	if base == "" || key == "" {
		return
	}
	get := func(route string) Row {
		b, status := request(base+route, "X-Admin-Key", key, nil)
		var data Row
		if status == 200 {
			json.Unmarshal(b, &data)
		}
		return data
	}
	counts := get("/admin/comments/piscine/counts")
	for len(ps) > 0 {
		batch := ps[:min(len(ps), 80)]
		ps = ps[len(batch):]
		var names []string
		for _, p := range batch {
			names = append(names, url.QueryEscape(str(p["login"])))
		}
		scores := get("/admin/evaluations/by-logins?logins=" + strings.Join(names, ","))
		for _, p := range batch {
			login := str(p["login"])
			if n, ok := counts[login].(float64); ok {
				p["commentCount"] = n
			}
			s := obj(scores[login])
			for _, k := range []string{"interviewPct", "interviewed", "evaluatorCount"} {
				switch v := s[k].(type) {
				case float64, bool:
					p[k] = v
				}
			}
		}
	}
}
