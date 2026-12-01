// Package routes builds the Gin engine: middleware plus every URL.
package routes

import (
	"net/http"

	"example.com/shop/internal/handlers"
	"example.com/shop/internal/middleware"
	"github.com/gin-gonic/gin"
)

func New(products *handlers.ProductHandler) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), middleware.RequestID())
	_ = r.SetTrustedProxies(nil) // we are not behind a proxy

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	p := r.Group("/products")
	p.GET("", products.List)
	p.POST("", products.Create)
	p.GET("/:id", products.Get)
	p.PUT("/:id", products.Update)
	p.DELETE("/:id", products.Delete)
	return r
}
