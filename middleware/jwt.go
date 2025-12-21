package middleware

import (
	"fmt"
	"net/http"
	"strings"
	"uas_peminjaman_aset_kampus/config"
	"uas_peminjaman_aset_kampus/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Butuh Token Authorization"})
			c.Abort()
			return
		}

		// Format token biasanya "Bearer <token_asli>", kita ambil token aslinya saja
		tokenString := strings.Split(authHeader, " ")[1]

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("metode sign tidak valid")
			}
			return []byte("rahasia_negara"), nil // Kunci rahasia harus sama dengan di auth.go
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token tidak valid"})
			c.Abort()
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if ok && token.Valid {
			// Simpan data user ke context biar bisa dipanggil di controller lain
			userID := uint(claims["user_id"].(float64))
			var user models.User
			config.DB.First(&user, userID)

			c.Set("currentUser", user)
		}

		c.Next()
	}
}

// PageAuthMiddleware - Middleware untuk halaman web, redirect ke login jika belum auth
func PageAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.Redirect(302, "/login")
			c.Abort()
			return
		}

		// Format token biasanya "Bearer <token_asli>", kita ambil token aslinya saja
		tokenString := strings.Split(authHeader, " ")[1]

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("metode sign tidak valid")
			}
			return []byte("rahasia_negara"), nil // Kunci rahasia harus sama dengan di auth.go
		})

		if err != nil || !token.Valid {
			c.Redirect(302, "/login")
			c.Abort()
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if ok && token.Valid {
			// Simpan data user ke context biar bisa dipanggil di controller lain
			userID := uint(claims["user_id"].(float64))
			var user models.User
			config.DB.First(&user, userID)

			c.Set("currentUser", user)
		}

		c.Next()
	}
}

// AdminMiddleware - Middleware untuk cek role admin
func AdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		user := c.MustGet("currentUser").(models.User)
		if user.Role != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"error": "Akses ditolak. Hanya admin yang bisa mengakses"})
			c.Abort()
			return
		}
		c.Next()
	}
}