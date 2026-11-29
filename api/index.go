package handler

import (
	"net/http"
	"os"
	"strings"
	"sync"

	"github.com/prompttosite/harness/internal/httpapi"
)

var (
	once sync.Once
	mux  *http.ServeMux
)

func getMux() *http.ServeMux {
	once.Do(func() {
		secret := strings.TrimSpace(os.Getenv("HARNESS_HMAC_SECRET"))
		srv := &httpapi.Server{
			Driver:     nil,
			Storage:    nil,
			HMACSecret: secret,
		}
		m := http.NewServeMux()
		srv.RegisterRoutes(m)
		m.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/" {
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`{"status":"ok","service":"prompttosite-go-harness","runtime":"vercel"}`))
				return
			}
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":"not found"}`))
		})
		mux = m
	})
	return mux
}

func Handler(w http.ResponseWriter, r *http.Request) {
	getMux().ServeHTTP(w, r)
}
