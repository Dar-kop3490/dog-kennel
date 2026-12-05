package main

import (
	"log"
	"net/http"
	"os"

	// "time"

	"microservice/common/broker"
	"microservice/common/events"
	"microservice/sales-service/handlers"
	"microservice/sales-service/storage"

	"github.com/gorilla/mux"
)

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[SALES] %s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}


func main() {
	port := env("PORT", "8082")
	natsURL := env("NATS_URL", "nats://nats:4222")
	catalogURL := env("CATALOG_URL", "http://catalog-service:8081")
	paymentURL := env("PAYMENT_URL", "http://payment-service:8083")

	b, err := broker.New(natsURL)
	if err != nil {
		log.Fatalf("[sales] broker: %v", err)
	}
	defer b.Close()

	store := storage.NewInMemory()
	h := handlers.New(store, b, catalogURL, paymentURL)

	// === Подписка на события от payment-service ===
	if err := b.Subscribe(events.TopicPaymentEvents, h.HandlePaymentEvent); err != nil {
		log.Fatalf("[sales] subscribe: %v", err)
	}

	r := mux.NewRouter()
	r.Use(loggingMiddleware)
	r.HandleFunc("/api/v1/reservations", h.CreateReservation).Methods("POST")
	r.HandleFunc("/api/v1/reservations", h.GetReservations).Methods("GET")
	r.HandleFunc("/api/v1/reservations/{id}", h.GetReservationByID).Methods("GET")
	r.HandleFunc("/internal/v1/reservations/{id}/status", h.PatchReservationStatus).Methods("PATCH")

	log.Printf("[sales] listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}