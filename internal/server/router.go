package server

import (
	"github.com/gin-gonic/gin"
	"github.com/patrickmn/go-cache"
)

func RegisterRoutes(r *gin.Engine, c *cache.Cache) {

	h := NewHandler(c)

	api := r.Group("/api/v1")

	api.GET("/prayer/today", h.Today)
	api.GET("/prayer/month", h.Month)
}
