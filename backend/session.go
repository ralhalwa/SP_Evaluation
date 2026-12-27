package main

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"
)

type entry struct {
	until time.Time
	rows  []Row
}
type session struct {
	mu    sync.Mutex
	token string
	until time.Time
	cache map[string]entry
}

var sessions = map[string]*session{}
var guard sync.Mutex

func current(r *http.Request) *session {
	c, e := r.Cookie("piscine")
	if e != nil {
		return nil
	}
	guard.Lock()
	defer guard.Unlock()
	s := sessions[c.Value]
	if s == nil || !time.Now().Before(s.until) {
		delete(sessions, c.Value)
		return nil
	}
	return s
}
func authorized(claims Row) bool {
	roles := obj(claims["https://hasura.io/jwt/claims"])
	allowed, _ := roles["x-hasura-allowed-roles"].([]any)
	for _, role := range allowed {
		if role == "admin" && roles["x-hasura-default-role"] == "admin" {
			return true
		}
	}
	return false
}
func login(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Header.Get("Content-Type") != "application/json" || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
		w.WriteHeader(403)
		return
	}
	cookie := &http.Cookie{Name: "piscine", Path: "/api", HttpOnly: true, SameSite: http.SameSiteStrictMode, Secure: r.TLS != nil, MaxAge: -1}
	if r.Method == "DELETE" {
		if c, e := r.Cookie("piscine"); e == nil {
			guard.Lock()
			delete(sessions, c.Value)
			guard.Unlock()
		}
		http.SetCookie(w, cookie)
		w.WriteHeader(204)
		return
	}
	var in struct{ Username, Password string }
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&in) != nil || in.Username == "" || strings.Contains(in.Username, ":") || in.Password == "" {
		w.WriteHeader(400)
		return
	}
	// Only trust tokens received directly from the school's HTTPS sign-in endpoint.
	basic := base64.StdEncoding.EncodeToString([]byte(in.Username + ":" + in.Password))
	b, status := request("https://learn.reboot01.com/api/auth/signin", "Authorization", "Basic "+basic, []byte{})
	if status != 200 {
		if status == 401 || status == 403 || status == 400 {
			w.WriteHeader(401)
		} else {
			w.WriteHeader(502)
		}
		return
	}
	var token string
	if json.Unmarshal(b, &token) != nil {
		w.WriteHeader(502)
		return
	}
	pieces := strings.Split(token, ".")
	if len(pieces) != 3 {
		w.WriteHeader(502)
		return
	}
	raw, _ := base64.RawURLEncoding.DecodeString(pieces[1])
	var claims Row
	if json.Unmarshal(raw, &claims) != nil || !authorized(claims) {
		w.WriteHeader(403)
		return
	}
	until := time.Unix(int64(num(claims["exp"]))-15, 0)
	if cap := time.Now().Add(8 * time.Hour); until.After(cap) {
		until = cap
	}
	if !until.After(time.Now()) {
		w.WriteHeader(401)
		return
	}
	cookie.Value = rand.Text()
	cookie.MaxAge = 0
	guard.Lock()
	for k, s := range sessions {
		if !time.Now().Before(s.until) {
			delete(sessions, k)
		}
	}
	sessions[cookie.Value] = &session{token: token, until: until, cache: map[string]entry{}}
	guard.Unlock()
	http.SetCookie(w, cookie)
	w.WriteHeader(204)
}
