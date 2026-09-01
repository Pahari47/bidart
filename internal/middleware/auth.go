package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/pahari47/bidart/internal/utils"
)

func AuthMiddleware(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")

		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error" : "authorization header is required",
			})
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)

		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error" : "authorization header is required",
			})
			c.Abort()
			return
		}

		token := parts[1]

		claims, err := utils.VerifyToken(token, secret)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error" : "authorization header is required",
			})
			c.Abort()
			return
		}
		c.Set("userId", claims.UserId)
		c.Next()
	}
}