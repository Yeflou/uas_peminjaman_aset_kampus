package models

import (
	"time"
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Username string `gorm:"unique;not null" json:"username"`
	Password string `gorm:"not null" json:"password"`
	Role     string `gorm:"default:'mahasiswa'" json:"role"`
}

type Asset struct {
	gorm.Model
	Name       string `json:"name"`
	Category   string `json:"category"`
	TotalStock int    `json:"total_stock"`
	Available  int    `json:"available"`
}

type Loan struct {
	gorm.Model
	UserID       uint       `json:"user_id"`
	AssetID      uint       `json:"asset_id"`
	Asset        Asset      `gorm:"foreignKey:AssetID" json:"asset"`
	User         User       `gorm:"foreignKey:UserID" json:"user"`
	BorrowDate   time.Time  `json:"borrow_date"`
	ReturnDate   time.Time  `json:"return_date"`
	ActualReturn *time.Time `json:"actual_return"`
	Status       string     `gorm:"default:'dipinjam'" json:"status"`
}