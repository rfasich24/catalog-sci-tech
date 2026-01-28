package handlers

import (
	"catalog-sci-tech/config"
	"catalog-sci-tech/models"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func CreateTransaction(c *gin.Context) {
	var input struct {
		ProductID uint `json:"product_id"`
		Quantity  int  `json:"quantity"`
	}

	// 1. Validasi Input JSON
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Input tidak valid"})
		return
	}

	// 2. Cari Produknya di Database
	var product models.Product
	if err := config.DB.First(&product, input.ProductID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Alat IoT tidak ditemukan"})
		return
	}

	// 3. Cek Apakah Stok Mencukupi
	if product.Stock < input.Quantity {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Stok tidak mencukupi!"})
		return
	}

	// 4. Hitung Total Harga
	totalPrice := product.Price * input.Quantity

	// 5. MULAI TRANSAKSI DATABASE (Agar data konsisten)
	tx := config.DB.Begin()

	// A. Kurangi Stok Produk
	product.Stock -= input.Quantity
	if err := tx.Save(&product).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal update stok"})
		return
	}

	// B. Catat Riwayat Transaksi
	newTransaction := models.Transaction{
		ProductID:       product.ID,
		Quantity:        input.Quantity,
		TotalPrice:      totalPrice,
		TransactionDate: time.Now(),
	}
	if err := tx.Create(&newTransaction).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat transaksi"})
		return
	}

	// C. Jika semua oke, Simpan Permanen (Commit)
	tx.Commit()

	c.JSON(http.StatusCreated, gin.H{
		"message":     "Transaksi Berhasil!",
		"total_bayar": totalPrice,
		"sisa_stok":   product.Stock,
	})
}
