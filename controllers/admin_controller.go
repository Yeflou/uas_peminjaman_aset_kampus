package controllers

import (
	"fmt"
	"net/http"
	"time"
	"uas_peminjaman_aset_kampus/config"
	"uas_peminjaman_aset_kampus/models"

	"github.com/gin-gonic/gin"
)

type StockUpdateInput struct {
	AssetID  uint `json:"asset_id" binding:"required"`
	NewStock int  `json:"new_stock" binding:"required"`
}

// Admin Dashboard
func PageAdminDashboard(c *gin.Context) {
	user := c.MustGet("currentUser").(models.User)
	if user.Role != "admin" {
		c.Redirect(302, "/dashboard")
		return
	}

	var assets []models.Asset
	var loans []models.Loan
	var users []models.User

	config.DB.Find(&assets)
	config.DB.Preload("Asset").Preload("User").Find(&loans)
	config.DB.Find(&users)

	c.HTML(http.StatusOK, "admin/dashboard.html", gin.H{
		"assets": assets,
		"loans":  loans,
		"users":  users,
	})
}

// Halaman Manajemen Stok Barang (Admin)
func PageManajemenStok(c *gin.Context) {
	var assets []models.Asset

	// Ambil semua data aset
	config.DB.Find(&assets)

	c.HTML(http.StatusOK, "admin/barang_list.html", gin.H{
		"assets": assets,
	})
}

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

// Menampilkan Halaman Dashboard Web
func PageDashboard(c *gin.Context) {
	var assets []models.Asset

	// Ambil user dari context
	user, exists := c.Get("currentUser")
	role := ""
	if exists {
		role = user.(models.User).Role
	}

	// Ambil semua data dari database
	config.DB.Find(&assets)

	// Kirim data ke template
	c.HTML(http.StatusOK, "dashboard.html", gin.H{
		"Title":  "Dashboard - Sistem Peminjaman Aset Kampus",
		"assets": assets,
		"Role":   role,
	})
}

// Update Asset (Admin only)
func UpdateAsset(c *gin.Context) {
	assetID := c.Param("id")
	var asset models.Asset
	var input models.Asset

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Cari asset yang akan diupdate
	if err := config.DB.First(&asset, assetID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Asset tidak ditemukan"})
		return
	}

	// Update data
	asset.Name = input.Name
	asset.Category = input.Category
	asset.TotalStock = input.TotalStock
	// Recalculate available stock
	asset.Available = input.TotalStock - (asset.TotalStock - asset.Available)

	config.DB.Save(&asset)
	c.JSON(http.StatusOK, gin.H{"message": "Asset berhasil diupdate!", "data": asset})
}

// Delete Asset (Admin only)
func DeleteAsset(c *gin.Context) {
	assetID := c.Param("id")
	var asset models.Asset

	if err := config.DB.First(&asset, assetID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Asset tidak ditemukan"})
		return
	}

	// Cek apakah masih ada peminjaman aktif
	var activeLoans int64
	config.DB.Model(&models.Loan{}).Where("asset_id = ? AND status = ?", assetID, "dipinjam").Count(&activeLoans)
	if activeLoans > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Tidak bisa hapus asset yang masih dipinjam"})
		return
	}

	config.DB.Delete(&asset)
	c.JSON(http.StatusOK, gin.H{"message": "Asset berhasil dihapus!"})
}

// Get All Loans (Admin only)
func GetAllLoans(c *gin.Context) {
	var loans []models.Loan

	// Preload Asset dan User untuk informasi lengkap
	config.DB.Preload("Asset").Preload("User").Find(&loans)

	c.JSON(http.StatusOK, gin.H{"data": loans})
}

// Get All Users (Admin only)
func GetAllUsers(c *gin.Context) {
	var users []models.User
	config.DB.Find(&users)
	c.JSON(http.StatusOK, gin.H{"data": users})
}

// Update Stok Barang (Admin)
func UpdateStock(c *gin.Context) {
	var input StockUpdateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.NewStock < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Stok tidak boleh negatif"})
		return
	}

	var asset models.Asset
	if err := config.DB.First(&asset, input.AssetID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Barang tidak ditemukan"})
		return
	}

	// Hitung available stock berdasarkan total stock dan peminjaman aktif
	var activeLoans int64
	config.DB.Model(&models.Loan{}).Where("asset_id = ? AND status = ?", input.AssetID, "dipinjam").Count(&activeLoans)

	available := input.NewStock - int(activeLoans)
	if available < 0 {
		available = 0
	}

	// Update stok menggunakan transaction
	tx := config.DB.Begin()

	asset.TotalStock = input.NewStock
	asset.Available = available

	if err := tx.Save(&asset).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal update stok"})
		return
	}

	tx.Commit()

	c.JSON(http.StatusOK, gin.H{
		"message": "Stok berhasil diupdate!",
		"data":    asset,
	})
}

// Get Stok Detail dengan Info Peminjaman
func GetStockDetail(c *gin.Context) {
	assetID := c.Param("id")

	var asset models.Asset
	if err := config.DB.First(&asset, assetID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Barang tidak ditemukan"})
		return
	}

	// Hitung peminjaman aktif
	var activeLoans int64
	config.DB.Model(&models.Loan{}).Where("asset_id = ? AND status = ?", assetID, "dipinjam").Count(&activeLoans)

	// Ambil detail peminjaman aktif
	var activeLoanDetails []models.Loan
	config.DB.Preload("User").Where("asset_id = ? AND status = ?", assetID, "dipinjam").Find(&activeLoanDetails)

	c.JSON(http.StatusOK, gin.H{
		"asset":             asset,
		"active_loans":      activeLoans,
		"active_loan_details": activeLoanDetails,
	})
}

// Reset Stok ke Kondisi Awal (Admin)
func ResetStock(c *gin.Context) {
	assetID := c.Param("id")

	var asset models.Asset
	if err := config.DB.First(&asset, assetID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Barang tidak ditemukan"})
		return
	}

	// Hitung peminjaman aktif
	var activeLoans int64
	config.DB.Model(&models.Loan{}).Where("asset_id = ? AND status = ?", assetID, "dipinjam").Count(&activeLoans)

	// Reset available stock berdasarkan peminjaman aktif
	available := asset.TotalStock - int(activeLoans)
	if available < 0 {
		available = 0
	}

	tx := config.DB.Begin()

	asset.Available = available
	if err := tx.Save(&asset).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal reset stok"})
		return
	}

	tx.Commit()

	c.JSON(http.StatusOK, gin.H{
		"message": "Stok berhasil direset!",
		"data":    asset,
	})
}

// Check for Overdue Loans and Create Notifications (Admin function)
func CheckOverdueLoans() {
	var overdueLoans []models.Loan

	// Cari peminjaman yang sudah lewat batas waktu dan belum dikembalikan
	now := time.Now()
	config.DB.Where("return_date < ? AND status = ? AND actual_return IS NULL", now, "dipinjam").Find(&overdueLoans)

	for _, loan := range overdueLoans {
		// Cek apakah sudah ada notifikasi overdue untuk peminjaman ini
		var existingNotification models.Notification
		config.DB.Where("user_id = ? AND type = ? AND message LIKE ?", loan.UserID, "overdue", "%"+loan.Asset.Name+"%").First(&existingNotification)

		if existingNotification.ID == 0 {
			// Buat notifikasi baru
			daysOverdue := int(now.Sub(loan.ReturnDate).Hours() / 24)
			notification := models.Notification{
				UserID:  loan.UserID,
				Title:   "Peminjaman Terlambat",
				Message: fmt.Sprintf("Barang '%s' sudah terlambat %d hari. Harap segera dikembalikan.", loan.Asset.Name, daysOverdue),
				Type:    "overdue",
			}
			config.DB.Create(&notification)
		}
	}
}

// Create Reminder Notifications (3 days before due date)
func CreateReminderNotifications() {
	var upcomingLoans []models.Loan

	// Cari peminjaman yang akan jatuh tempo dalam 3 hari
	reminderDate := time.Now().AddDate(0, 0, 3)
	config.DB.Where("return_date BETWEEN ? AND ? AND status = ? AND actual_return IS NULL", time.Now(), reminderDate, "dipinjam").Find(&upcomingLoans)

	for _, loan := range upcomingLoans {
		// Cek apakah sudah ada reminder untuk peminjaman ini
		var existingNotification models.Notification
		config.DB.Where("user_id = ? AND type = ? AND message LIKE ?", loan.UserID, "reminder", "%"+loan.Asset.Name+"%").First(&existingNotification)

		if existingNotification.ID == 0 {
			// Buat reminder
			daysLeft := int(loan.ReturnDate.Sub(time.Now()).Hours() / 24)
			notification := models.Notification{
				UserID:  loan.UserID,
				Title:   "Pengingat Pengembalian",
				Message: fmt.Sprintf("Barang '%s' harus dikembalikan dalam %d hari lagi.", loan.Asset.Name, daysLeft),
				Type:    "reminder",
			}
			config.DB.Create(&notification)
		}
	}
}
