package models

import (
	"gorm.io/gorm"
)

type Asset struct {
	gorm.Model
	Name       string `json:"name"`
	Category   string `json:"category"`
	TotalStock int    `json:"total_stock"`
	Available  int    `json:"available"`
}
