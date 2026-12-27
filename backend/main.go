package main

import (
	"database/sql"
	"encoding/json"
	_ "github.com/mattn/go-sqlite3"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
)

var db *sql.DB

type Review struct {
	Year           *int
	Decision, Note string
	Version        int
}

func (cfg Rules) evaluate(p Row, y *int) (string, string) {
	age, known := p["age"].(int)
	if known && age < cfg.Age {
		return "Fail", "Below minimum age at Piscine start"
	}
	if y != nil && *y < cfg.Year {
		return "Fail", "Below minimum university year"
	}
	if !known || y == nil {
		return "Pending", "Verify age and university year"
	}
	if cfg.CP1 > 0 && p["cp1"].(int) < cfg.CP1 {
		return "Fail", "Below checkpoint 1 minimum"
	}
	b, c := p["cp2"].(int), p["cp3"].(int)
	if b >= cfg.CP2 && c >= cfg.CP3 {
		return "Pass", "Both targets met"
	}
	if b < cfg.CP2 && c >= cfg.Compensate {
		return "Pass", "Checkpoint 3 compensates for checkpoint 2"
	}
	if b >= cfg.Retry2 && c >= cfg.Retry3 {
		return "Retest", "Close to the checkpoint targets"
	}
	return "Fail", "Below the retest range"
}
func api(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	errOut := func(code int) { http.Error(w, http.StatusText(code), code) }
	send := func(x any) { w.Header().Set("Content-Type", "application/json"); json.NewEncoder(w).Encode(x) }
	s := current(r)
	if s == nil {
		errOut(401)
		return
	}
	cfg, err := readRules()
	if err != nil {
		errOut(500)
		return
	}
	admin := true
	fresh := r.URL.Query().Get("refresh") == "1"
	es, e := s.fetch(events, 0, fresh)
	if e != nil {
		errOut(502)
		return
	}
	if r.PathValue("id") == "" {
		send(Row{"events": es, "admin": admin})
		return
	}
	id, _ := strconv.Atoi(r.PathValue("id"))
	start := ""
	for _, ev := range es {
		if num(ev["id"]) == id {
			start = str(ev["startAt"])
		}
	}
	if start == "" {
		errOut(404)
		return
	}
	rows, e := s.fetch(people, id, fresh)
	if e != nil {
		errOut(502)
		return
	}
	if r.Pattern == "GET /api/piscines/{id}/participants/{login}/photo" {
		s.photo(w, rows, r.PathValue("login"))
		return
	}
	mods, e := s.fetch(modules, 0, fresh)
	if e != nil {
		errOut(502)
		return
	}
	selected := map[string]bool{}
	for _, m := range mods {
		selected[str(m["userLogin"])] = true
	}
	login := r.PathValue("login")
	ps := []Row{}
	stats := Row{}
	sums := [5]float64{}
	for _, row := range rows {
		p := profile(row, start, selected)
		p["hasPhoto"] = hasPhoto(obj(row["user"]))
		l := str(p["login"])
		if l == "" || login != "" && login != l {
			continue
		}
		if r.Method == "PUT" {
			if !admin || r.Header.Get("Content-Type") != "application/json" || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
				errOut(403)
				return
			}
			var v Review
			if json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&v) != nil || v.Year != nil && (*v.Year < 0 || *v.Year > 12) || len(v.Note) > 2000 || !(v.Decision == "" || v.Decision == "Pass" || v.Decision == "Fail" || v.Decision == "Retest" || v.Decision == "Next year") {
				errOut(400)
				return
			}
			res, e := db.Exec("INSERT INTO reviews VALUES(?,?,?,?,?,1) ON CONFLICT(event,login) DO UPDATE SET year=excluded.year,decision=excluded.decision,note=excluded.note,version=version+1 WHERE version=?", id, l, v.Year, v.Decision, v.Note, v.Version)
			if e != nil {
				errOut(500)
				return
			}
			if n, _ := res.RowsAffected(); n == 0 {
				errOut(409)
				return
			}
		}
		var v Review
		e = db.QueryRow("SELECT year,decision,note,version FROM reviews WHERE event=? AND login=?", id, l).Scan(&v.Year, &v.Decision, &v.Note, &v.Version)
		if e != nil && e != sql.ErrNoRows {
			errOut(500)
			return
		}
		detected, estimated := cfg.automaticYear(p)
		p["entryAge"] = cfg.Entry
		year := v.Year
		if year == nil {
			year = detected
		}
		if admin {
			p["detectedYear"] = detected
			p["estimatedYear"] = estimated && v.Year == nil
		}
		p["status"], p["reason"] = cfg.evaluate(p, year)
		if !admin {
			delete(p, "age")
			delete(p, "university")
			delete(p, "degree")
			delete(p, "qualification")
			delete(p, "reason")
			v.Note = ""
			v.Year = nil
		}
		p["review"] = v
		ps = append(ps, p)
		for i, k := range []string{"level", "cp1", "cp2", "cp3"} {
			switch n := p[k].(type) {
			case int:
				sums[i] += float64(n)
			case float64:
				sums[i] += n
			}
		}
		if selected[l] {
			sums[4]++
		}
	}
	if admin {
		timeline(ps)
	}
	if login != "" {
		if len(ps) == 0 {
			errOut(404)
			return
		}
		send(ps[0])
		return
	}
	switch r.PathValue("kind") {
	case "participants":
		send(ps)
	case "statistics", "checkpoints":
		for i, k := range strings.Fields("averageLevel cp1 cp2 cp3") {
			stats[k] = sums[i] / float64(max(1, len(ps)))
		}
		stats["total"] = len(ps)
		stats["selected"] = sums[4]
		n, known := 0, 0
		for _, p := range ps {
			if b, ok := p["interviewed"].(bool); ok {
				known++
				if b {
					n++
				}
			}
		}
		if known > 0 {
			stats["interviewed"] = n
		}
		send(stats)
	default:
		errOut(404)
	}
}
func main() {
	if raw, err := os.ReadFile("../.env"); err == nil {
		for _, line := range strings.Split(string(raw), "\n") {
			key, value, ok := strings.Cut(strings.TrimSuffix(line, "\r"), "=")
			if ok && (key == "TIMELINE_KEY" || key == "TIMELINE_URL" || key == "GRAPHQL_ENDPOINT" || key == "SCHOOL_LINK") && os.Getenv(key) == "" {
				os.Setenv(key, value)
			}
		}
		school = env("SCHOOL_LINK", school)
	}
	var e error
	db, e = sql.Open("sqlite3", "reviews.db?_busy_timeout=5000")
	if e != nil {
		log.Fatal(e)
	}
	_, e = db.Exec("CREATE TABLE IF NOT EXISTS reviews(event INTEGER,login TEXT,year INTEGER,decision TEXT,note TEXT,version INTEGER,PRIMARY KEY(event,login))")
	if e != nil {
		log.Fatal(e)
	}
	if _, err := db.Exec(schema); err != nil {
		log.Fatal(err)
	}
	for _, m := range []string{"GET", "PUT"} {
		http.HandleFunc(m+" /api/piscines/settings", settings)
	}
	os.Chmod("reviews.db", 0600)
	http.HandleFunc("POST /api/session", login)
	http.HandleFunc("DELETE /api/session", login)
	http.HandleFunc("GET /api/piscines/{id}/participants/{login}/photo", api)
	http.HandleFunc("GET /api/piscines", api)
	http.HandleFunc("GET /api/piscines/{id}/{kind}", api)
	for _, m := range []string{"GET", "PUT"} {
		http.HandleFunc(m+" /api/piscines/{id}/participants/{login}", api)
	}
	http.Handle("/", http.FileServer(http.Dir("../frontend/dist")))
	log.Print("http://127.0.0.1:8080")
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", nil))
}
