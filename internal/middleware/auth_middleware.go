package middleware
import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"workout-tarcker/pkg/jwt"
)
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header is missing"})
			c.Abort()
			return
		}
		tokenParts :=strings.Split(authHeader, " ")
		if len(tokenParts) !=2 || tokenParts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization header"})
			c.Abort()
			return
		}
		token := tokenParts[1]
		claims, err := jwt.VerifyToken(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			c.Abort()
			return
		}
			c.Set("user_id", claims.UserID)

		c.Next()
	}
}