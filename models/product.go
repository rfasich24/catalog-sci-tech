package models

import "time"

type Product struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"type:varchar(100);not null" json:"name" binding:"required"`
	Category  string    `gorm:"type:varchar(50)" json:"category" binding:"required"`
	Price     int       `gorm:"not null" json:"price" binding:"required,gt=0"`
	Stock     int       `gorm:"not null" json:"stock" binding:"required,gte=0"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
