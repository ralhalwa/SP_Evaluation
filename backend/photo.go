package main

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

func hasPhoto(u Row) bool { return num(u["id"]) > 0 && strings.TrimSpace(str(u["picture"])) != "" }

func (s *session) photo(w http.ResponseWriter, rows []Row, login string) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
	for _, row := range rows {
		u := obj(row["user"])
		if login == "" || str(u["login"]) != login || !hasPhoto(u) {
			continue
		}
		params := url.Values{"token": {s.token}, "fileId": {str(u["picture"])}, "userId": {strconv.Itoa(num(u["id"]))}}
		data, status := request(school+"/api/storage?"+params.Encode(), "", "", nil)
		if status != 200 {
			break
		}
		mime := http.DetectContentType(data)
		switch mime {
		case "image/jpeg", "image/png", "image/gif", "image/webp":
			w.Header().Set("Content-Type", mime)
			w.Write(data)
			return
		}
		break
	}
	w.WriteHeader(http.StatusNotFound)
}
