package models

import (
	"time"
)

type Transaction struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	ProductID       uint      `json:"product_id"`
	Product         Product   `gorm:"foreignKey:ProductID" json:"product"` // Relasi ke tabel Product
	Quantity        int       `json:"quantity"`
	TotalPrice      int       `json:"total_price"`
	TransactionDate time.Time `json:"transaction_date"`
}
