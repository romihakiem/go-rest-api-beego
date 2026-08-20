package config

import (
	"fmt"
	"log"
	"os"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"go-rest-api-beego/models"
)

// DB adalah instance GORM global yang diakses langsung oleh controllers
// (config.DB.Where(...), config.DB.Create(...), dst).
//
// Ini BEDA dari skeleton lain yang menyuntikkan *gorm.DB lewat field struct
// handler (mis. ItemHandler{DB: db}). Beego membuat instance controller BARU
// untuk setiap request lewat reflection saat route dicocokkan (bukan memakai
// instance yang kamu daftarkan di routers.Init()), jadi field apa pun yang
// kamu set manual pada instance yang didaftarkan TIDAK ikut terbawa ke
// instance yang benar-benar menangani request. Variable package-level ini
// adalah cara paling sederhana & umum dipakai di ekosistem Beego untuk
// membagikan dependency seperti koneksi DB ke semua controller.
var DB *gorm.DB

// ConnectDB membuka koneksi ke MySQL menggunakan GORM dan
// menjalankan AutoMigrate untuk semua model yang dibutuhkan.
func ConnectDB() *gorm.DB {
	user := getEnv("DB_USER", "root")
	pass := getEnv("DB_PASSWORD", "")
	host := getEnv("DB_HOST", "127.0.0.1")
	port := getEnv("DB_PORT", "3306")
	name := getEnv("DB_NAME", "test_go_api")

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		user, pass, host, port, name)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		log.Fatalf("Gagal terhubung ke database: %v", err)
	}

	if err := db.AutoMigrate(&models.User{}, &models.Item{}); err != nil {
		log.Fatalf("Gagal menjalankan migrasi: %v", err)
	}

	log.Println("Database berhasil terhubung dan termigrasi")

	DB = db
	return db
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
