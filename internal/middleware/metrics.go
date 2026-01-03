package middleware

import (
	"log"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/labstack/echo/v4"
)

var (
	TotalRequests uint64
	TotalErrors   uint64
)

func MetricsMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		start := time.Now()

		atomic.AddUint64(&TotalRequests, 1)

		err := next(c)

		if err != nil || c.Response().Status >= 400 {
			atomic.AddUint64(&TotalErrors, 1)
		}

		duration := time.Since(start)
		log.Printf("[METRICS] Path: %s | Status: %d | Duration: %v", c.Path(), c.Response().Status, duration)

		return err
	}
}

func MetricsHandler(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]uint64{
		"total_requests": atomic.LoadUint64(&TotalRequests),
		"total_errors":   atomic.LoadUint64(&TotalErrors),
	})
}
