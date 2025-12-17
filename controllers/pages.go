package controllers

import (
	"net/http"
	"uas_peminjaman_aset_kampus/config"
	"uas_peminjaman_aset_kampus/models"

	"github.com/gin-gonic/gin"
)

// Menampilkan Halaman Login
func PageLogin(c *gin.Context) {
	c.HTML(http.StatusOK, "login.html", nil)
}

// Menampilkan Halaman Register
func PageRegister(c *gin.Context) {
	c.HTML(http.StatusOK, "register.html", nil)
}

// Menampilkan Halaman Peminjaman Saya
func PageMyLoans(c *gin.Context) {
	c.HTML(http.StatusOK, "my_loans.html", nil)
}

// Update Dashboard (Agar bisa menampilkan data barang realtime)
func PageDashboard(c *gin.Context) {
	var assets []models.Asset
	config.DB.Find(&assets)
	c.HTML(http.StatusOK, "index.html", gin.H{
		"assets": assets,
	})
}