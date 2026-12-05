package main

import (
	"log"
	"net/http"
	"os"

	"microservice/common/broker"
	"microservice/common/events"
	"microservice/notification-service/handlers"
	"microservice/notification-service/storage"

	"github.com/gorilla/mux"
)

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[NOTICE] %s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

func main() {
	port := env("PORT", "8084")
	natsURL := env("NATS_URL", "nats://nats:4222")

	b, err := broker.New(natsURL)
	if err != nil {
		log.Fatalf("[notification] broker: %v", err)
	}
	defer b.Close()

	store := storage.NewInMemory()
	h := handlers.New(store, b)

	// Подписка на события из sales-events
	if err := b.Subscribe(events.TopicSalesEvents, h.HandleSalesEvent); err != nil {
		log.Fatalf("[notification] subscribe: %v", err)
	}

	r := mux.NewRouter()

	r.Use(loggingMiddleware)
	
	r.HandleFunc("/api/v1/notifications", h.GetNotifications).Methods("GET")
	r.HandleFunc("/internal/v1/notifications/send", h.SendNotification).Methods("POST")

	log.Printf("[notification] listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}