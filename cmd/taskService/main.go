package main

import (
	"log"

	"OSRESTAPI/internal/config"
	"OSRESTAPI/internal/database"
	"OSRESTAPI/internal/middleware"
	taskHttp "OSRESTAPI/internal/taskService/http"

	"github.com/labstack/echo/v4"
	echoMiddleware "github.com/labstack/echo/v4/middleware"
)

func main() {
	database.InitPostgres()
	database.InitRedis()

	e := echo.New()

	e.Use(echoMiddleware.RequestLoggerWithConfig(echoMiddleware.RequestLoggerConfig{
		LogStatus:  true,
		LogURI:     true,
		LogMethod:  true,
		LogLatency: true,
		LogValuesFunc: func(c echo.Context, v echoMiddleware.RequestLoggerValues) error {
			log.Printf("REQUEST: method=%v uri=%v status=%v latency=%v", v.Method, v.URI, v.Status, v.Latency)
			return nil
		},
	}))

	e.Use(echoMiddleware.CORS())
	e.Use(middleware.MetricsMiddleware)

	h := taskHttp.NewTaskHandler()

	e.GET("/health", h.HealthCheck)
	e.GET("/metrics", middleware.MetricsHandler)

	e.GET("/tasks", h.GetTasks)
	e.GET("/tasks/:id", h.GetTask)
	e.POST("/tasks", h.CreateTask)
	e.PUT("/tasks/:id", h.UpdateTask)
	e.DELETE("/tasks/:id", h.DeleteTask)

	port := config.GetEnv("PORT", "8081")
	log.Println("Task Service running on :" + port)
	e.Start(":" + port)
}
