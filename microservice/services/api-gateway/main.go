package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"

	"github.com/gorilla/mux"
)

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[Gateway] %s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

func main() {
	port := env("PORT", "8080")
	r := mux.NewRouter()
	r.Use(loggingMiddleware)
	mount(r, "/api/v1/puppies", env("CATALOG_URL", "http://catalog-service:8081"))
	mount(r, "/api/v1/reservations", env("SALES_URL", "http://sales-service:8082"))
	mount(r, "/api/v1/payments", env("PAYMENT_URL", "http://payment-service:8083"))
	mount(r, "/api/v1/notifications", env("NOTIFICATION_URL", "http://notification-service:8084"))

	r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	}).Methods("GET")

	log.Printf("[GATEWAY] Listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}

func mount(r *mux.Router, prefix, target string) {
	u, _ := url.Parse(target)
	proxy := httputil.NewSingleHostReverseProxy(u)
	
	originalDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		log.Printf("[GATEWAY] Proxying %s %s -> %s", req.Method, req.URL.Path, target)
		originalDirector(req)
	}
	r.PathPrefix(prefix).Handler(proxy)
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" { return v }
	return def
}