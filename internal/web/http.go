package web

import (
	"io"
	"log"
	"net/http"
	"path"
	"regexp"
	"strings"
	"time"
)

func crossOrigin(w http.ResponseWriter, r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" || origin == "http://"+r.Host || origin == "https://"+r.Host {
		return false
	}
	h := w.Header()
	h.Set("Access-Control-Allow-Origin", "*")
	h.Set("Access-Control-Allow-Credentials", "true")
	if r.Method == http.MethodOptions {
		h.Set("Access-Control-Allow-Headers", "Origin,Content-Length,Content-Type,Authorization")
		h.Set("Access-Control-Allow-Methods", "GET,POST,PUT,PATCH,DELETE,OPTIONS")
		h.Set("Access-Control-Max-Age", "43200")
		w.WriteHeader(http.StatusNoContent)
		return true
	}
	h.Set("Access-Control-Expose-Headers", "Content-Length")
	return false
}

var invalidPrefix = regexp.MustCompile("[^a-zA-Z0-9/-]")

func redirect(w http.ResponseWriter, r *http.Request, target string) {
	prefix := invalidPrefix.ReplaceAllString(path.Clean(r.Header.Get("X-Forwarded-Prefix")), "")
	if prefix != "" {
		target = strings.TrimRight(path.Clean(prefix), "/") + target
	}
	url := *r.URL
	url.Path = target
	status := http.StatusTemporaryRedirect
	if r.Method == http.MethodGet {
		status = http.StatusMovedPermanently
	}
	http.Redirect(w, r, url.String(), status)
}

// Handler keeps method mismatches as 404 and only enables HEAD on static routes.
func Handler(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		defer func() {
			if v := recover(); v != nil {
				log.Printf("request panic: %v", v)
				w.WriteHeader(http.StatusInternalServerError)
			}
			log.Printf("%s %s %v", r.Method, r.URL.Path, time.Since(start))
		}()
		p := r.URL.Path
		allowed := r.Method != http.MethodHead || p == "/" || p == "//" || p == "/static" || strings.HasPrefix(p, "/static/")
		if allowed && (p == "/static" || p == "//") && (r.Method == http.MethodGet || r.Method == http.MethodHead) {
			if p == "/static" {
				redirect(w, r, "/static/")
			} else {
				redirect(w, r, "/")
			}
			return
		}
		// Use the decoded path for route parameters, as on the original API.
		if r.URL.RawPath != "" {
			r = r.Clone(r.Context())
			r.URL.RawPath = ""
		}
		matched := false
		if allowed && (p == path.Clean(p) || p == path.Clean(p)+"/") {
			_, pattern := mux.Handler(r)
			matched = pattern != ""
			if !matched && strings.HasSuffix(p, "/") && p != "/" {
				alt := r.Clone(r.Context())
				alt.URL.Path = strings.TrimSuffix(p, "/")
				if _, pat := mux.Handler(alt); pat != "" {
					redirect(w, r, alt.URL.Path)
					return
				}
			}
		}
		if crossOrigin(w, r) {
			return
		}
		if !matched {
			w.Header().Set("Content-Type", "text/plain")
			w.WriteHeader(http.StatusNotFound)
			io.WriteString(w, "404 page not found")
			return
		}
		mux.ServeHTTP(w, r)
	})
}
