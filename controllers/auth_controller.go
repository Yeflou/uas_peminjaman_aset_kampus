package controllers

import (
	"net/http"
	"time"
	"uas_peminjaman_aset_kampus/config"
	"uas_peminjaman_aset_kampus/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// Input JSON untuk Register/Login
type AuthInput struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type RegisterInput struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Role     string `json:"role,omitempty"` // Optional, default to 'user'
}

// Menampilkan Halaman Login
func PageLogin(c *gin.Context) {
	c.HTML(http.StatusOK, "auth/login.html", gin.H{
		"Title": "Login",
	})
}

// Menampilkan Halaman Register
func PageRegister(c *gin.Context) {
	c.HTML(http.StatusOK, "auth/register.html", gin.H{
		"Title": "Register",
	})
}

func Register(c *gin.Context) {
	var input RegisterInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Set default role to 'user' if not specified
	if input.Role == "" {
		input.Role = "user"
	}

	// Check if user is logged in (for admin role assignment)
	userInterface, exists := c.Get("currentUser")
	if exists {
		user := userInterface.(models.User)
		// Only admin can create admin users
		if input.Role == "admin" && user.Role != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"error": "Hanya admin yang bisa membuat akun admin"})
			return
		}
	} else {
		// Public registration - only allow 'user' role
		if input.Role != "user" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Pendaftaran publik hanya bisa membuat akun user"})
			return
		}
	}

	// 1. Hash Password (biar aman tidak terbaca di database)
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)

	newUser := models.User{
		Username: input.Username,
		Password: string(hashedPassword),
		Role:     input.Role,
	}

	// 2. Simpan ke Database
	if err := config.DB.Create(&newUser).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mendaftar, username mungkin sudah ada"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Berhasil daftar! Silakan login."})
}

func Login(c *gin.Context) {
	var input AuthInput
	var user models.User

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 1. Cari user berdasarkan username
	if err := config.DB.Where("username = ?", input.Username).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Username atau password salah"})
		return
	}

	// 2. Cek Password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Username atau password salah"})
		return
	}

	// 3. Bikin Token JWT
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"role":    user.Role,
		"exp":     time.Now().Add(time.Hour * 24).Unix(), // Token berlaku 24 jam
	})

	tokenString, err := token.SignedString([]byte("rahasia_negara")) // "rahasia_negara" adalah Secret Key
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token": tokenString,
		"role": user.Role,
	})
}

// Debug endpoint - Cek user admin
func DebugAdmin(c *gin.Context) {
	var user models.User
	if err := config.DB.Where("username = ?", "admin").First(&user).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Admin user not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id": user.ID,
		"username": user.Username,
		"role": user.Role,
		"password_hash_length": len(user.Password),
	})
}

// Debug endpoint - Cek semua users
func DebugUsers(c *gin.Context) {
	var users []models.User
	config.DB.Find(&users)

	var result []gin.H
	for _, user := range users {
		result = append(result, gin.H{
			"id": user.ID,
			"username": user.Username,
			"role": user.Role,
			"password_hash_length": len(user.Password),
		})
	}

	c.JSON(http.StatusOK, gin.H{"users": result})
}

// Debug endpoint - Fix admin role
func FixAdminRole(c *gin.Context) {
	result := config.DB.Model(&models.User{}).Where("username = ?", "admin").Update("role", "admin")
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update admin role"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Admin role fixed", "affected_rows": result.RowsAffected})
}

// Debug endpoint - Test password
func TestPassword(c *gin.Context) {
	var user models.User
	if err := config.DB.Where("username = ?", "admin").First(&user).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Admin user not found"})
		return
	}

	// Test password admin123
	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte("admin123"))

	c.JSON(http.StatusOK, gin.H{
		"username": user.Username,
		"role": user.Role,
		"password_matches": err == nil,
		"hash": user.Password,
	})
}

// Force fix admin account
func ForceFixAdmin(c *gin.Context) {
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)

	result := config.DB.Model(&models.User{}).Where("username = ?", "admin").Updates(map[string]interface{}{
		"role":     "admin",
		"password": string(hashedPassword),
	})

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fix admin"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Admin fixed successfully",
		"affected_rows": result.RowsAffected,
	})
}
