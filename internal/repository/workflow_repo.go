package repository

import (
	"github.com/nama-anda/aset-lacak-pro-api/internal/model"
	"gorm.io/gorm"
)

type WorkflowRepository interface {
	GetTotalSteps(workflowID uint) (int64, error)
}

type workflowRepository struct {
	db *gorm.DB
}

func NewWorkflowRepository(db *gorm.DB) WorkflowRepository {
	return &workflowRepository{db: db}
}

func (r *workflowRepository) GetTotalSteps(workflowID uint) (int64, error) {
	var count int64
	err := r.db.Model(&model.ApprovalStep{}).Where("workflow_id = ?", workflowID).Count(&count).Error
	return count, err
}
