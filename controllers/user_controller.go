package controllers

import (
	"net/http"
	"time"
	"uas_peminjaman_aset_kampus/config"
	"uas_peminjaman_aset_kampus/models"

	"github.com/gin-gonic/gin"
)

type LoanInput struct {
	AssetID uint `json:"asset_id" binding:"required"`
	Days    int  `json:"days" binding:"required"` // Mau pinjam berapa hari?
}

// Menampilkan Halaman Peminjaman Saya
func PageMyLoans(c *gin.Context) {
	c.HTML(http.StatusOK, "user/history.html", nil)
}

// Menampilkan Halaman Form Peminjaman
func PagePinjamForm(c *gin.Context) {
	c.HTML(http.StatusOK, "user/pinjam_form.html", gin.H{
		"Title": "Pinjam Barang - Sistem Peminjaman Aset Kampus",
	})
}

// Fungsi Meminjam Barang
func BorrowAsset(c *gin.Context) {
	// Ambil data user yang sedang login dari Middleware
	user := c.MustGet("currentUser").(models.User)

	var input LoanInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var asset models.Asset
	// 1. Cek apakah barang ada dan stok tersedia
	if err := config.DB.First(&asset, input.AssetID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Barang tidak ditemukan"})
		return
	}

	if asset.Available <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Stok barang habis!"})
		return
	}

	// 2. Buat Transaksi Peminjaman
	loan := models.Loan{
		UserID:     user.ID,
		AssetID:    input.AssetID,
		BorrowDate: time.Now(),
		ReturnDate: time.Now().AddDate(0, 0, input.Days), // Hari ini + input hari
		Status:     "dipinjam",
	}

	// 3. Simpan Peminjaman & Kurangi Stok
	tx := config.DB.Begin() // Pakai transaction biar aman

	// Lock asset row untuk prevent race condition
	if err := tx.Set("gorm:query_option", "FOR UPDATE").First(&asset, input.AssetID).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengakses data barang"})
		return
	}

	// Double check stok setelah lock
	if asset.Available <= 0 {
		tx.Rollback()
		c.JSON(http.StatusBadRequest, gin.H{"error": "Stok barang habis!"})
		return
	}

	if err := tx.Create(&loan).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal meminjam"})
		return
	}

	// Kurangi stok available dengan atomic update
	if err := tx.Model(&asset).Update("available", asset.Available-1).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal update stok"})
		return
	}

	tx.Commit()
	c.JSON(http.StatusOK, gin.H{"message": "Berhasil meminjam!", "data": loan})
}

// Fungsi Mengembalikan Barang
func ReturnAsset(c *gin.Context) {
	loanID := c.Param("id")
	var loan models.Loan

	// 1. Cari data peminjaman
	if err := config.DB.First(&loan, loanID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Data peminjaman tidak ditemukan"})
		return
	}

	if loan.Status == "kembali" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Barang ini sudah dikembalikan sebelumnya"})
		return
	}

	// 2. Update Status Peminjaman
	now := time.Now()
	loan.ActualReturn = &now

	// Cek terlambat atau tidak
	if now.After(loan.ReturnDate) {
		loan.Status = "terlambat"
	} else {
		loan.Status = "kembali"
	}

	// 3. Kembalikan Stok Barang
	var asset models.Asset

	tx := config.DB.Begin()

	// Lock asset row untuk prevent race condition
	if err := tx.Set("gorm:query_option", "FOR UPDATE").First(&asset, loan.AssetID).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengakses data barang"})
		return
	}

	if err := tx.Save(&loan).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal update peminjaman"})
		return
	}

	// Tingkatkan stok available dengan atomic update
	if err := tx.Model(&asset).Update("available", asset.Available+1).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal kembalikan stok"})
		return
	}

	tx.Commit()
	c.JSON(http.StatusOK, gin.H{"message": "Barang berhasil dikembalikan!", "status": loan.Status})
}

// Lihat History Peminjaman Saya
func MyLoans(c *gin.Context) {
	// Pastikan user ada di context (dipasang oleh middleware)
	userData, exists := c.Get("currentUser")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User tidak terdeteksi"})
		return
	}
	user := userData.(models.User)

	var loans []models.Loan

	// Preload("Asset") agar nama barangnya muncul juga
	config.DB.Preload("Asset").Where("user_id = ?", user.ID).Find(&loans)

	c.JSON(http.StatusOK, gin.H{"data": loans})
}

// Get User Notifications
func GetMyNotifications(c *gin.Context) {
	user := c.MustGet("currentUser").(models.User)
	var notifications []models.Notification

	config.DB.Where("user_id = ?", user.ID).Order("created_at DESC").Find(&notifications)

	c.JSON(http.StatusOK, gin.H{"data": notifications})
}

// Mark Notification as Read
func MarkNotificationRead(c *gin.Context) {
	user := c.MustGet("currentUser").(models.User)
	notificationID := c.Param("id")

	var notification models.Notification
	if err := config.DB.Where("id = ? AND user_id = ?", notificationID, user.ID).First(&notification).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Notifikasi tidak ditemukan"})
		return
	}

	now := time.Now()
	notification.IsRead = true
	notification.ReadAt = &now
	config.DB.Save(&notification)

	c.JSON(http.StatusOK, gin.H{"message": "Notifikasi telah dibaca"})
}

// Get Unread Notification Count
func GetUnreadNotificationCount(c *gin.Context) {
	user := c.MustGet("currentUser").(models.User)
	var count int64

	config.DB.Model(&models.Notification{}).Where("user_id = ? AND is_read = ?", user.ID, false).Count(&count)

	c.JSON(http.StatusOK, gin.H{"count": count})
}
