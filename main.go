package main

import (
	"example/web-service-gin/ports"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	ports.SetupRoutes(router)

	router.Run("localhost:8080")
}
