package middleware

import (
	"auth-service/pkg/jwt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	jwtlib "github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {

		authHeader := c.GetHeader("Authorization")

		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "token required"})
			c.Abort()
			return
		}

		tokenString := strings.Replace(authHeader, "Bearer ", "", 1)

		// 🔥 cek blacklist
		if jwt.IsBlacklisted(tokenString) {
			c.JSON(401, gin.H{"error": "token expired / logout"})
			c.Abort()
			return
		}

		// parse JWT
		token, err := jwtlib.Parse(tokenString, func(token *jwtlib.Token) (interface{}, error) {
			return []byte("SECRET_KEY"), nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			c.Abort()
			return
		}

		// 🔥 DI SINI TEMPATNYA
		if claims, ok := token.Claims.(jwtlib.MapClaims); ok {
			c.Set("email", claims["email"])
			c.Set("role", claims["role"])
		}

		c.Next()
	}
}

func AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {

		role := c.GetString("role")

		if role != "ADMIN" {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "akses hanya untuk admin",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
