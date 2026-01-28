# Catalog SCI Tech - IoT Inventory & Transaction API

Sistem manajemen inventaris dan pencatatan transaksi e-commerce khusus untuk alat-alat IoT (Internet of Things). Proyek ini dibangun sebagai portofolio Backend Engineer dengan fokus pada integritas data dan efisiensi API.

## 🚀 Fitur Utama

- **CRUD Katalog Produk:** Manajemen stok alat IoT
- **Sistem Checkout Otomatis:** Mengurangi stok produk dan mencatat transaksi secara atomik (Database Transaction).
- **Dashboard Laporan:** Ringkasan total pendapatan, unit terjual, dan riwayat transaksi.
- **Validasi Data:** Mencegah input harga negatif atau stok tidak valid.
- **Database Relasional:** Menggunakan PostgreSQL untuk menjamin keamanan data.

## 🛠️ Tech Stack

- **Language:** Go (Golang)
- **Framework:** Gin Web Framework
- **ORM:** GORM
- **Database:** PostgreSQL
- **Tooling:** Thunder Client (API Testing), DBeaver (DB Manager)

## 📁 Struktur Proyek

- `/config`: Pengaturan koneksi PostgreSQL.
- `/models`: Definisi tabel database dan skema relasi.
- `/handlers`: Logika bisnis dan pengolahan API.
- `main.go`: Inisialisasi server dan routing.

## ⚙️ Cara Menjalankan

1. Pastikan PostgreSQL sudah aktif dan buat database `catalog_sci_tech`.
2. Clone repository ini.
3. Jalankan `go mod tidy` untuk mengunduh library.
4. Sesuaikan kredensial database di `config/db.go`.
5. Jalankan aplikasi dengan `go run .`.

## 📌 Endpoint API

| Method | Endpoint        | Fungsi                       |
| ------ | --------------- | ---------------------------- |
| GET    | `/products`     | Melihat daftar alat IoT      |
| POST   | `/products`     | Tambah alat baru ke katalog  |
| PUT    | `/products/:id` | Update harga atau stok alat  |
| POST   | `/checkout`     | Simulasi pembelian barang    |
| GET    | `/dashboard`    | Laporan keuangan & transaksi |
