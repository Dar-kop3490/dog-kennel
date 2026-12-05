package main

import (
	"log"
	"net/http"
	"os"

	// "time"

	"microservice/common/broker"
	"microservice/payment-service/handlers"
	"microservice/payment-service/storage"

	"github.com/gorilla/mux"
)

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[PAYMENT] %s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

func main() {
	port := env("PORT", "8083")
	natsURL := env("NATS_URL", "nats://nats:4222")

	b, err := broker.New(natsURL)
	if err != nil {
		log.Fatalf("[payment] broker: %v", err)
	}
	defer b.Close()

	store := storage.NewInMemory()
	h := handlers.New(store, b)

	r := mux.NewRouter()

	r.Use(loggingMiddleware)
	r.HandleFunc("/api/v1/payments/{id}", h.GetPayment).Methods("GET")
	r.HandleFunc("/internal/v1/payments", h.CreatePayment).Methods("POST")
	r.HandleFunc("/internal/v1/payments/{id}/refund", h.RefundPayment).Methods("POST")

	log.Printf("[payment] listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}