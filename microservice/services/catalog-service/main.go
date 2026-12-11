package main

import (
	"log"
	"net/http"
	"os"

	"microservice/catalog-service/handlers"
	"microservice/catalog-service/storage"

	"github.com/gorilla/mux"
)

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[CATALOG] %s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

func main() {
	port := env("PORT", "8081")
	store := storage.NewInMemory()
	h := handlers.New(store)

	r := mux.NewRouter()

	r.Use(loggingMiddleware)
	// Public
	r.HandleFunc("/api/v1/puppies", h.GetPuppies).Methods("GET")
	r.HandleFunc("/api/v1/puppies/{id}", h.GetPuppyByID).Methods("GET")
	// Internal
	r.HandleFunc("/internal/v1/puppies/{id}", h.GetInternalPuppyByID).Methods("GET")
	r.HandleFunc("/internal/v1/puppies/{id}/status", h.PatchInternalPuppyStatus).Methods("PATCH")

	log.Printf("[catalog] listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}