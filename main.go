import (
	"net/http"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	r := routes.SetupRoutes()

	// Prometheus endpoint
	r.Handle("/metrics", promhttp.Handler())

	http.ListenAndServe(":8080", r)
}