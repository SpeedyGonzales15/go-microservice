package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/SpeedyGonzales15/go-microservice/handlers"
	"github.com/SpeedyGonzales15/go-microservice/metrics"
	"github.com/SpeedyGonzales15/go-microservice/utils"

	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	metrics.InitMetrics()
	utils.InitLogger()

	r := mux.NewRouter()

	r.Use(utils.RateLimitMiddleware)
	r.Use(metrics.MetricsMiddleware)

	api := r.PathPrefix("/api").Subrouter()
	api.HandleFunc("/users", handlers.GetUsersHandler).Methods("GET")
	api.HandleFunc("/users/{id}", handlers.GetUserHandler).Methods("GET")
	api.HandleFunc("/users", handlers.CreateUserHandler).Methods("POST")
	api.HandleFunc("/users/{id}", handlers.UpdateUserHandler).Methods("PUT")
	api.HandleFunc("/users/{id}", handlers.DeleteUserHandler).Methods("DELETE")

	r.Handle("/metrics", promhttp.Handler())

	r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("Сервер запущен на порту %s", port)
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
