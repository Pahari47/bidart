package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// SetupRouter function to setup the router
func SetupRouter() *gin.Engine {
	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "OK"})
	})

	return r
}