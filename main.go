package main

import (
	"log"
	"net/http"

	"devops-monitor/routes"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	r := routes.SetupRoutes()

	// Prometheus endpoint
	r.Handle("/metrics", promhttp.Handler())

	log.Println("🚀 Server running on port 8080...")
	log.Fatal(http.ListenAndServe(":8080", r))
}
