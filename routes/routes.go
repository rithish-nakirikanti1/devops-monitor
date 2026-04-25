package routes

import (
	"github.com/gorilla/mux"
	"devops-monitor/handlers"
)

func SetupRoutes() *mux.Router {
	r := mux.NewRouter()

	r.HandleFunc("/health", handlers.HealthCheck).Methods("GET")
	r.HandleFunc("/cpu", handlers.CPUUsage).Methods("GET")
	r.HandleFunc("/memory", handlers.MemoryUsage).Methods("GET")

	return r
}