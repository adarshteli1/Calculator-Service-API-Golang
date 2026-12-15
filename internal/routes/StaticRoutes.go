package routes

import (
	"Calculator/internal/handler"

	"github.com/gin-gonic/gin"
)

func StaticRoutes(incomingRoutes *gin.Engine, version string) {
	incomingRoutes.POST("/cal", handler.CalculateHandler())
	incomingRoutes.GET("/version", func(c *gin.Context) {
		c.JSON(200, gin.H{"version": version})
	})
}
