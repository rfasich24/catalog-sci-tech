package handlers

import (
	"catalog-sci-tech/config"
	"catalog-sci-tech/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// 1. Menampilkan Semua Produk (GET)
func GetProducts(c *gin.Context) {
	var products []models.Product
	if err := config.DB.Find(&products).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data"})
		return
	}
	c.JSON(http.StatusOK, products)
}

// 2. Menambah Produk Baru (POST) + VALIDASI
func CreateProduct(c *gin.Context) {
	var newProduct models.Product

	// ShouldBindJSON akan mengecek tag 'binding' di models/product.go
	if err := c.ShouldBindJSON(&newProduct); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Validasi Gagal: Pastikan Nama & Kategori terisi, Harga > 0, dan Stok >= 0",
		})
		return
	}

	if err := config.DB.Create(&newProduct).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan ke database"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Alat IoT berhasil ditambahkan!",
		"data":    newProduct,
	})
}

// 3. Update Produk (PUT) + VALIDASI
func UpdateProduct(c *gin.Context) {
	id := c.Param("id")
	var product models.Product

	if err := config.DB.First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Alat IoT tidak ditemukan!"})
		return
	}

	var input models.Product
	// Cek validasi data yang dikirim untuk update
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data update tidak valid"})
		return
	}

	// Update kolom yang diperlukan
	config.DB.Model(&product).Updates(models.Product{
		Name:     input.Name,
		Category: input.Category,
		Price:    input.Price,
		Stock:    input.Stock,
	})

	c.JSON(http.StatusOK, gin.H{
		"message": "Katalog berhasil diperbarui!",
		"data":    product,
	})
}
