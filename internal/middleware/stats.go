package middleware

import (
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"api-gateway/internal/stats"
)

// Stats records every proxied request into the store. The dashboard's own
// routes (/dashboard, /stats, /mock) are skipped so they don't drown out real traffic.
func Stats(store *stats.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		path := c.Request.URL.Path
		if path == "/" || path == "/stats" || strings.HasPrefix(path, "/dashboard") || strings.HasPrefix(path, "/mock") {
			return
		}
		store.Record(stats.Entry{
			Time:      start,
			Method:    c.Request.Method,
			Path:      path,
			Status:    c.Writer.Status(),
			LatencyMs: float64(time.Since(start).Microseconds()) / 1000,
		})
	}
}
