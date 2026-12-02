// Package mock is a tiny built-in upstream used when DEMO_MODE=true, so the
// gateway can be shown off without running a separate backend.
package mock

import (
	"math/rand"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

func Handler(c *gin.Context) {
	path := c.Param("path")

	switch {
	case strings.HasSuffix(path, "/slow"):
		time.Sleep(800 * time.Millisecond)
		c.JSON(http.StatusOK, gin.H{"message": "this one took a while"})
	case strings.HasSuffix(path, "/missing"):
		time.Sleep(time.Duration(10+rand.Intn(30)) * time.Millisecond)
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
	case strings.HasSuffix(path, "/error"):
		time.Sleep(time.Duration(10+rand.Intn(30)) * time.Millisecond)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "something broke upstream"})
	default:
		time.Sleep(time.Duration(15+rand.Intn(90)) * time.Millisecond)
		c.JSON(http.StatusOK, gin.H{
			"message": "hello from the demo upstream",
			"path":    path,
			"method":  c.Request.Method,
		})
	}
}
