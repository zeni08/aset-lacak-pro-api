package repository

import (
	"github.com/nama-anda/aset-lacak-pro-api/internal/model"
	"gorm.io/gorm"
)

type ApprovalRepository interface {
	CreateHistory(history model.ApprovalHistory) error
}

type approvalRepository struct {
	db *gorm.DB
}

func NewApprovalRepository(db *gorm.DB) ApprovalRepository {
	return &approvalRepository{db: db}
}

func (r *approvalRepository) CreateHistory(history model.ApprovalHistory) error {
	return r.db.Create(&history).Error
}
