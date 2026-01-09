package http_in

import (
	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {
	SetupAlbumRoutes(router)
}
