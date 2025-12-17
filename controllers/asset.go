package controllers

import (
	"net/http"
	"uas_peminjaman_aset_kampus/config"
	"uas_peminjaman_aset_kampus/models"

	"github.com/gin-gonic/gin"
)

// Menambah Barang Baru (API JSON)
func CreateAsset(c *gin.Context) {
	var input models.Asset
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Set stok tersedia sama dengan total stok awal
	input.Available = input.TotalStock

	config.DB.Create(&input)
	c.JSON(http.StatusOK, gin.H{"message": "Barang berhasil ditambahkan!", "data": input})
}

// Melihat Semua Barang (API JSON)
func GetAssets(c *gin.Context) {
	var assets []models.Asset
	config.DB.Find(&assets)
	c.JSON(http.StatusOK, gin.H{"data": assets})
}

// === FUNGSI BARU UNTUK HTML ===
// Menampilkan Halaman Dashboard Web
func PageDashboard(c *gin.Context) {
	var assets []models.Asset
	
	// Ambil semua data dari database
	config.DB.Find(&assets)

	// Kirim data ke file index.html
	c.HTML(http.StatusOK, "index.html", gin.H{
		"assets": assets,
	})
}