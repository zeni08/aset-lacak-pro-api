package repository

import (
	"github.com/nama-anda/aset-lacak-pro-api/internal/model"
	"gorm.io/gorm"
)

// Interface mendefinisikan "kontrak" untuk repository
type RequestRepository interface {
	Create(request model.PurchaseRequest) (model.PurchaseRequest, error)
	FindAll() ([]model.PurchaseRequest, error)
	FindByID(id uint) (model.PurchaseRequest, error)
	Update(request model.PurchaseRequest) (model.PurchaseRequest, error)
}

// Struct berisi koneksi database
type requestRepository struct {
	db *gorm.DB
}

// NewRequestRepository adalah constructor untuk membuat instance repository
func NewRequestRepository(db *gorm.DB) RequestRepository {
	return &requestRepository{db: db}
}

// Create mengimplementasikan fungsi untuk membuat data baru
func (r *requestRepository) Create(request model.PurchaseRequest) (model.PurchaseRequest, error) {
	if err := r.db.Create(&request).Error; err != nil {
		return model.PurchaseRequest{}, err
	}
	return request, nil
}

// FindAll mengimplementasikan fungsi untuk mengambil semua data
func (r *requestRepository) FindAll() ([]model.PurchaseRequest, error) {
	var requests []model.PurchaseRequest

	// Gunakan Preload("Requester") untuk otomatis mengambil data user terkait
	// dan Order("created_at desc") untuk mengurutkan dari yang terbaru
	if err := r.db.Preload("Requester").Order("created_at desc").Find(&requests).Error; err != nil {
		return nil, err
	}
	return requests, nil
}

func (r *requestRepository) FindByID(id uint) (model.PurchaseRequest, error) {
	var request model.PurchaseRequest
	// First akan mengembalikan error jika data tidak ditemukan
	if err := r.db.Preload("Requester").First(&request, id).Error; err != nil {
		return model.PurchaseRequest{}, err
	}
	return request, nil
}

func (r *requestRepository) Update(request model.PurchaseRequest) (model.PurchaseRequest, error) {
	// GORM Save akan mengupdate semua kolom
	if err := r.db.Save(&request).Error; err != nil {
		return model.PurchaseRequest{}, err
	}
	return request, nil
}
