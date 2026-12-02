package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"api-gateway/internal/config"
	"api-gateway/internal/dashboard"
	"api-gateway/internal/handlers"
	"api-gateway/internal/middleware"
	"api-gateway/internal/mock"
	"api-gateway/internal/proxy"
	"api-gateway/internal/stats"
)

func main() {
	config.LoadEnv()

	port := config.GetEnv("PORT", "8080")
	demo := config.GetEnv("DEMO_MODE", "false") == "true"

	// In demo mode the gateway proxies to a small built-in upstream (/mock),
	// so the dashboard has something to show without a separate backend.
	defaultTarget := "http://localhost:9000"
	if demo {
		defaultTarget = "http://localhost:" + port + "/mock"
	}
	target := config.GetEnv("TARGET_SERVICE", defaultTarget)

	store := stats.New()
	router := gin.Default()

	// Middleware
	router.Use(middleware.Logger())
	router.Use(middleware.Stats(store))

	// Health
	router.GET("/health", handlers.HealthCheck)

	// Live dashboard
	router.GET("/", func(c *gin.Context) { c.Redirect(http.StatusFound, "/dashboard") })
	router.GET("/dashboard", dashboard.Page)
	router.GET("/stats", dashboard.Stats(store))

	// Built-in demo upstream
	if demo {
		router.Any("/mock/*path", mock.Handler)
	}

	// Proxy route
	router.Any("/api/*path", proxy.ReverseProxy(target))

	log.Println("Gateway running on port:", port)
	log.Println("Forwarding requests to:", target)
	log.Println("Dashboard: http://localhost:" + port + "/dashboard")

	router.Run(":" + port)
}
