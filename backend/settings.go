package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
)

type Rules struct{ Age, Year, Entry, CP1, CP2, CP3, Compensate, Retry2, Retry3 int }

var defaults = Rules{18, 2, 18, 0, 4, 5, 6, 3, 4}

const schema = "CREATE TABLE IF NOT EXISTS settings(id INTEGER PRIMARY KEY, rules TEXT NOT NULL)"

func (v Rules) valid() bool {
	return v.Age >= 1 && v.Age <= 100 && v.Year >= 1 && v.Year <= 4 && v.Entry >= 1 && v.Entry <= 100 && v.CP1 >= 0 && v.CP1 <= 5 && v.CP2 >= 0 && v.CP2 <= 7 && v.CP3 >= 0 && v.CP3 <= 12 && v.Compensate >= v.CP3 && v.Compensate <= 12 && v.Retry2 >= 0 && v.Retry2 <= v.CP2 && v.Retry3 >= 0 && v.Retry3 <= v.CP3
}
func readRules() (Rules, error) {
	var raw string
	e := db.QueryRow("SELECT rules FROM settings WHERE id=1").Scan(&raw)
	if e == sql.ErrNoRows {
		return defaults, nil
	}
	if e != nil {
		return Rules{}, e
	}
	var v Rules
	if json.Unmarshal([]byte(raw), &v) != nil || !v.valid() {
		return v, errors.New("invalid rules")
	}
	return v, nil
}
func settings(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if current(r) == nil {
		w.WriteHeader(401)
		return
	}
	if r.Method == "PUT" {
		if r.Header.Get("Content-Type") != "application/json" || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
			w.WriteHeader(403)
			return
		}
		var v Rules
		v = Rules{-1, -1, -1, -1, -1, -1, -1, -1, -1}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&v) != nil || !v.valid() {
			w.WriteHeader(400)
			return
		}
		b, _ := json.Marshal(v)
		if _, e := db.Exec("INSERT OR REPLACE INTO settings VALUES(1,?)", string(b)); e != nil {
			w.WriteHeader(500)
			return
		}
	}
	v, e := readRules()
	if e != nil {
		w.WriteHeader(500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Row{"values": v, "defaults": defaults})
}
