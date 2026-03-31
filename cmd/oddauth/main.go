package main

import (
	"crypto/subtle"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"tea.kareha.org/site/oddauth/internal/config"
)

func unauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", `Basic realm="Restricted"`)
	http.Error(w, "Unauthorized", http.StatusUnauthorized)
}

func basicAuth(cfg *config.Config, handler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		needAuth := false
		for _, p := range cfg.Paths {
			if strings.HasPrefix(r.URL.Path, p) {
				needAuth = true
				break
			}
		}

		if !needAuth {
			handler.ServeHTTP(w, r)
			return
		}

		user, pass, ok := r.BasicAuth()
		if !ok {
			unauthorized(w)
			return
		}
		if subtle.ConstantTimeCompare([]byte(user), []byte(cfg.Auth.Username)) != 1 {
			unauthorized(w)
			return
		}
		if bcrypt.CompareHashAndPassword([]byte(cfg.Auth.PasswordHash), []byte(pass)) != nil {
			unauthorized(w)
			return
		}

		handler.ServeHTTP(w, r)
	})
}

func main() {
	cfg := config.Load("config.yaml")

	target, err := url.Parse(cfg.Proxy.Target)
	if err != nil {
		log.Fatalf("invalid target URL: %v", err)
	}
	proxy := httputil.NewSingleHostReverseProxy(target)

	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		log.Printf("proxy error: %v", err)
		http.Error(w, "Bad Gateway", http.StatusBadGateway)
	}

	proxy.Director = func(req *http.Request) {
		req.URL.Scheme = target.Scheme
		req.URL.Host = target.Host
		// preserve the original Host header
		req.Host = req.Host
	}

	handler := basicAuth(cfg, proxy)
	server := &http.Server{
		Addr:    cfg.Proxy.Addr,
		Handler: handler,
	}
	log.Println("Proxy running on http://" + cfg.Proxy.Addr + " -> " + cfg.Proxy.Target)
	log.Fatal(server.ListenAndServe())
}
