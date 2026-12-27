package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRules(t *testing.T) {
	for _, c := range []struct {
		age, y, b, c int
		want         string
	}{{18, 2, 4, 5, "Pass"}, {22, 2, 3, 5, "Retest"}, {19, 3, 3, 6, "Pass"}, {17, 3, 6, 9, "Fail"}, {18, 1, 5, 7, "Fail"}, {18, 2, 2, 4, "Fail"}} {
		got, _ := defaults.evaluate(Row{"age": c.age, "cp2": c.b, "cp3": c.c}, &c.y)
		if got != c.want {
			t.Error(c, got)
		}
	}
}
func TestFlow(t *testing.T) {
	for _, q := range []string{events, people, modules} {
		if strings.Count(q, "{") != strings.Count(q, "}") {
			t.Fatal("query")
		}
	}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			fmt.Fprint(w, "a.eyJleHAiOjIwMDAwMDAwMDB9.b")
			return
		}
		var m Row
		json.NewDecoder(r.Body).Decode(&m)
		switch m["query"] {
		case events:
			fmt.Fprint(w, `{"data":{"event":[{"id":1,"startAt":"2026-01-01"}]}}`)
		case people:
			fmt.Fprint(w, `{"data":{"event_user":[{"user":{"login":"test","dateOfBirth":"2008-01-01","CP2":{"aggregate":{"count":3}},"CP3":{"aggregate":{"count":5}}}}]}}`)
		case modules:
			fmt.Fprint(w, `{"data":{"event_user":[]}}`)
		}
	}))
	defer s.Close()
	school = s.URL
	t.Setenv("GRAPHQL_ENDPOINT", s.URL)
	t.Setenv("TOKEN", "test")
	t.Setenv("ADMIN_PASSWORD", "local")
	t.Setenv("TIMELINE_URL", "")
	db, _ = sql.Open("sqlite3", ":memory:")
	defer db.Close()
	db.Exec(schema)
	db.Exec("CREATE TABLE reviews(event INTEGER,login TEXT,year INTEGER,decision TEXT,note TEXT,version INTEGER,PRIMARY KEY(event,login))")
	for _, method := range []string{"PUT", "GET"} {
		r := httptest.NewRequest(method, "/", strings.NewReader(`{"Year":2,"Decision":"Pass"}`))
		sessions["test"] = &session{token: "test", until: time.Now().Add(time.Minute), cache: map[string]entry{}}
		r.AddCookie(&http.Cookie{Name: "piscine", Value: "test"})
		r.SetPathValue("id", "1")
		r.SetPathValue("login", "test")
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		api(w, r)
		if !strings.Contains(w.Body.String(), `"status":"Retest"`) || !strings.Contains(w.Body.String(), `"Decision":"Pass"`) {
			t.Fatal(w.Body.String())
		}
	}
}
func TestDegree(t *testing.T) {
	for s, n := range map[string]int{"Second year programming student": 2, "1st-year": 1, "Year 3": 3, "BSc 2026": 0, "first year or second year": 0} {
		y := degreeYear(s)
		if (n == 0 && y != nil) || (n > 0 && (y == nil || *y != n)) {
			t.Error(s)
		}
	}
}
func TestAccess(t *testing.T) {
	for _, role := range []string{"admin", "user", ""} {
		claims := Row{"https://hasura.io/jwt/claims": Row{"x-hasura-default-role": role, "x-hasura-allowed-roles": []any{role}}}
		if authorized(claims) != (role == "admin") {
			t.Fatal(role)
		}
	}
	r := httptest.NewRequest("GET", "/", nil)
	r.SetBasicAuth("admin", "local")
	w := httptest.NewRecorder()
	api(w, r)
	if w.Code != 401 || w.Header().Get("WWW-Authenticate") != "" {
		t.Fatal("old login")
	}
}
func TestAutomaticYear(t *testing.T) {
	for age, want := range map[int]int{18: 1, 19: 2, 20: 3, 21: 4, 22: 4, 40: 4} {
		y, est := defaults.automaticYear(Row{"age": age, "degree": "Bachelor's degree of Computer Science"})
		if !est || y == nil || *y != want {
			t.Fatal(age)
		}
	}
	if y, est := defaults.automaticYear(Row{"age": 22, "degree": "First year programming student"}); est || y == nil || *y != 1 {
		t.Fatal("explicit year")
	}
	if y, _ := defaults.automaticYear(Row{}); y != nil {
		t.Fatal("missing age")
	}
}
func TestSettings(t *testing.T) {
	db, _ = sql.Open("sqlite3", ":memory:")
	defer db.Close()
	db.Exec(schema)
	sessions["settings"] = &session{until: time.Now().Add(time.Minute)}
	defer delete(sessions, "settings")
	save := func(v Rules, want int) {
		body, _ := json.Marshal(v)
		r := httptest.NewRequest("PUT", "/", strings.NewReader(string(body)))
		r.Header.Set("Content-Type", "application/json")
		r.AddCookie(&http.Cookie{Name: "piscine", Value: "settings"})
		w := httptest.NewRecorder()
		settings(w, r)
		if w.Code != want {
			t.Fatal(w.Code)
		}
	}
	v := defaults
	v.CP2 = 3
	save(v, 200)
	stored, e := readRules()
	if e != nil || stored != v {
		t.Fatal(e)
	}
	y := 2
	if status, _ := stored.evaluate(Row{"age": 21, "cp2": 3, "cp3": 5}, &y); status != "Pass" {
		t.Fatal(status)
	}
	v.Retry2 = 5
	save(v, 400)
	save(defaults, 200)
	if got, _ := readRules(); got != defaults {
		t.Fatal(got)
	}
}
