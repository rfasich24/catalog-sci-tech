package config

import (
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	// GANTI 'user=fasich' dengan nama user Mac Anda (ketik 'whoami' di terminal jika lupa)
	dsn := "host=localhost user=mac dbname=catalog_sci_tech port=5432 sslmode=disable"
	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		panic("Gagal menghubungkan ke database!")
	}

	DB = database
	fmt.Println("Berhasil terkoneksi ke Database Catalog SCI Tech!")
}
