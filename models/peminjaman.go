package models

import (
	"time"
	"gorm.io/gorm"
)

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

type Notification struct {
	gorm.Model
	UserID    uint      `json:"user_id"`
	User      User      `gorm:"foreignKey:UserID" json:"user"`
	Title     string    `json:"title"`
	Message   string    `json:"message"`
	Type      string    `json:"type"` // overdue, reminder, system
	IsRead    bool      `gorm:"default:false" json:"is_read"`
	ReadAt    *time.Time `json:"read_at"`
}
