package config

import (
	"fmt"
	"log"
	// Import sesuai nama modul baru
	"uas_peminjaman_aset_kampus/models" 

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	// GANTI 'root' dengan password PostgreSQL-mu!
	// Nama database sudah disesuaikan jadi 'peminjaman'
	dsn := "host=localhost user=postgres password=123 dbname=peminjaman port=5432 sslmode=disable TimeZone=Asia/Jakarta"

	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("Gagal koneksi ke database PostgreSQL!")
	}

	// Auto Migrate
	err = database.AutoMigrate(&models.User{}, &models.Asset{}, &models.Loan{}, &models.Notification{})
	if err != nil {
		log.Fatal("Gagal migrasi database:", err)
	}

	DB = database
	fmt.Println("✅ Koneksi Database 'peminjaman' Berhasil!")
}