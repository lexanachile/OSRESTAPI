package main

import (
	"log"
	"net/http"

	"OSRESTAPI/internal/config"
	"OSRESTAPI/internal/gateway/auth"
	"OSRESTAPI/internal/gateway/proxy"
	"OSRESTAPI/internal/middleware"

	"github.com/golang-jwt/jwt/v5"
	echojwt "github.com/labstack/echo-jwt/v4"
	"github.com/labstack/echo/v4"
	echoMiddleware "github.com/labstack/echo/v4/middleware"
)

func main() {
	jwtSecret := []byte(config.GetEnv("JWT_SECRET", "1111"))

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

	e.Use(echoMiddleware.Recover())
	e.Use(echoMiddleware.RateLimiter(echoMiddleware.NewRateLimiterMemoryStore(20)))
	e.Use(echoMiddleware.CORS())
	e.Use(middleware.MetricsMiddleware)

	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})
	e.GET("/metrics", middleware.MetricsHandler)

	e.POST("/login", auth.Login(jwtSecret))

	protected := e.Group("")
	protected.Use(echojwt.WithConfig(echojwt.Config{
		SigningKey: jwtSecret,
		NewClaimsFunc: func(c echo.Context) jwt.Claims {
			return new(auth.JwtCustomClaims)
		},
	}))

	protected.Any("/*", proxy.Handler)

	log.Println("Gateway running on :8080")
	e.Start(":8080")
}
