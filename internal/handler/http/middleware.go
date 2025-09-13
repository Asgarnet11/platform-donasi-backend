package http

import (
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// AuthMiddleware adalah middleware untuk memvalidasi token JWT
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. Ambil header Authorization
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authorization header is required"})
			return
		}

		// 2. Periksa apakah formatnya "Bearer <token>" dan ambil tokennya
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authorization header format must be Bearer {token}"})
			return
		}
		tokenString := parts[1]

		// 3. Parse dan validasi token
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			// Pastikan algoritma signing adalah yang kita harapkan (HS256)
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return []byte(os.Getenv("JWT_SECRET")), nil
		})

		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token: " + err.Error()})
			return
		}

		// 4. Jika token valid, ekstrak claims dan teruskan ke handler selanjutnya
		if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
			// Simpan user ID di dalam context Gin agar bisa diakses oleh handler
			userID := claims["sub"].(string)
			c.Set("userID", userID)
			c.Next() // Lanjutkan ke handler selanjutnya
		} else {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token claims"})
			return
		}
	}
}

func XenditWebhookMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		callbackToken := c.GetHeader("x-callback-token")
		expectedToken := os.Getenv("XENDIT_CALLBACK_VERIFICATION_TOKEN")

		if callbackToken != expectedToken {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid callback token"})
			return
		}
		c.Next()
	}
}
