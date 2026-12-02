// Package dashboard serves the live traffic page and the JSON behind it.
package dashboard

import (
	_ "embed"
	"net/http"

	"github.com/gin-gonic/gin"

	"api-gateway/internal/stats"
)

//go:embed index.html
var page []byte

func Page(c *gin.Context) {
	c.Data(http.StatusOK, "text/html; charset=utf-8", page)
}

func Stats(store *stats.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.JSON(http.StatusOK, store.Snapshot())
	}
}
