package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// Config adalah struct untuk menampung semua konfigurasi aplikasi
type Config struct {
	DB        *gorm.DB
	JWTSecret string
}

// LoadConfig memuat konfigurasi dari .env dan menginisialisasi koneksi DB
func LoadConfig() (*Config, error) {
	// Memuat file .env
	err := godotenv.Load()
	if err != nil {
		return nil, fmt.Errorf("error loading .env file: %w", err)
	}

	jwtSecret := os.Getenv("JWT_SECRET_KEY")

	// Membuat Data Source Name (DSN) untuk koneksi MySQL
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
	)

	// Membuka koneksi ke database
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return &Config{DB: db, JWTSecret: jwtSecret}, nil
	}

	return &Config{DB: db}, nil
}
