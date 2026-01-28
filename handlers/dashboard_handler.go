package handlers

import (
	"catalog-sci-tech/config"
	"catalog-sci-tech/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetDashboard(c *gin.Context) {
	var transactions []models.Transaction

	// 1. Ambil semua data transaksi beserta data produknya (Preload)
	// Preload("Product") gunanya untuk menarik data Nama Produk dari tabel sebelah
	if err := config.DB.Preload("Product").Find(&transactions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data laporan"})
		return
	}

	var totalOmzet int
	var totalQty int

	// 2. Hitung statistik sederhana
	for _, t := range transactions {
		totalOmzet += t.TotalPrice
		totalQty += t.Quantity
	}

	// 3. Kirim respon dashboard
	c.JSON(http.StatusOK, gin.H{
		"summary": gin.H{
			"total_pendapatan":   totalOmzet,
			"total_unit_terjual": totalQty,
			"jumlah_transaksi":   len(transactions),
		},
		"history": transactions,
	})
}
