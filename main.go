package main

import (
	"catalog-sci-tech/config"
	"catalog-sci-tech/handlers" // Import folder handlers
	"catalog-sci-tech/models"

	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDB()
	config.DB.AutoMigrate(&models.Product{}, &models.Transaction{})

	r := gin.Default()

	// Route Produk
	r.GET("/products", handlers.GetProducts)
	r.POST("/products", handlers.CreateProduct)
	r.PUT("/products/:id", handlers.UpdateProduct)

	// Route Transaksi & Laporan
	r.POST("/checkout", handlers.CreateTransaction)
	r.GET("/dashboard", handlers.GetDashboard) // <--- Tambahkan Ini

	r.Run(":8080")
}
