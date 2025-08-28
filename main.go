package main

import (
	"fmt"
	"math/rand"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	totalRequests = promauto.NewCounter(prometheus.CounterOpts{
		Name: "total_requests",
		Help: "The total number of processed requests",
	})

	requestLatency = promauto.NewHistogram(prometheus.HistogramOpts{
		Name:    "request_latency_seconds",
		Help:    "Latency of requests in seconds.",
		Buckets: prometheus.LinearBuckets(0.01, 0.01, 10),
	})

	errorCount = promauto.NewCounter(prometheus.CounterOpts{
		Name: "error_count",
		Help: "The total number of errors",
	})
)

func helloHandler(c echo.Context) error {
	totalRequests.Inc()
	start := time.Now()

	time.Sleep(time.Duration(rand.Intn(150)) * time.Millisecond)

	if rand.Intn(10) < 2 {
		errorCount.Inc()
		fmt.Println("Simulated an error")
		return c.String(http.StatusInternalServerError, "Internal Server Error")
	}

	duration := time.Since(start)
	requestLatency.Observe(duration.Seconds())

	return c.String(http.StatusOK, "Hello, World!")
}

func main() {
	rand.New(rand.NewSource(time.Now().UnixNano()))

	e := echo.New()

	e.GET("/", helloHandler)
	e.GET("/metrics", echo.WrapHandler(promhttp.Handler()))

	fmt.Println("Metrics available at http://localhost:8081/metrics")
	e.Start(":8081")
}
