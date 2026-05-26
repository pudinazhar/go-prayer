package main

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/patrickmn/go-cache"
	"github.com/pudinazhar/go-prayer/internal/server"
)

func main() {

	c := cache.New(10*time.Minute, 15*time.Minute)

	r := gin.Default()

	server.RegisterRoutes(r, c)

	r.Run(":8087")
}
