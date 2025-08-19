package model

import (
	"time"
)

// User merepresentasikan tabel 'users'
type User struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Name         string    `gorm:"size:255;not null" json:"name"`
	Email        string    `gorm:"size:255;not null;unique" json:"email"`
	PasswordHash string    `gorm:"size:255;not null" json:"-"` // Jangan kirim password hash di JSON
	RoleID       uint      `json:"role_id"`
	CreatedAt    time.Time `json:"created_at"`
}

// Role merepresentasikan tabel 'roles'
type Role struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	Name        string `gorm:"size:50;not null;unique" json:"name"`
	Description string `json:"description"`
}

// PurchaseRequest merepresentasikan tabel 'purchase_requests'
type PurchaseRequest struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	RequesterUserID uint      `gorm:"not null" json:"requester_user_id"`
	ItemName        string    `gorm:"size:255;not null" json:"item_name"`
	Quantity        int       `gorm:"not null" json:"quantity"`
	Justification   string    `gorm:"not null" json:"justification"`
	EstimatedCost   float64   `gorm:"type:decimal(12,2)" json:"estimated_cost"`
	Status          string    `gorm:"size:50;default:'PENDING'" json:"status"`
	CurrentStep     int       `gorm:"default:1" json:"current_step"`
	WorkflowID      uint      `json:"workflow_id"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	// Relasi untuk mendapatkan data pemohon
	Requester User `gorm:"foreignKey:RequesterUserID" json:"requester"`
}

// ApprovalHistory merepresentasikan tabel 'approval_history'
type ApprovalHistory struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	RequestID      uint      `gorm:"not null" json:"request_id"`
	StepNumber     int       `gorm:"not null" json:"step_number"`
	ApproverUserID uint      `gorm:"not null" json:"approver_user_id"`
	Decision       string    `gorm:"size:50;not null" json:"decision"`
	Comments       string    `json:"comments"`
	ApprovedAt     time.Time `json:"approved_at"`

	Approver User `gorm:"foreignKey:ApproverUserID" json:"approver"`
}

// Kita bisa tambahkan struct untuk Asset, ApprovalWorkflow, dll di sini nanti.
// Fokus pada User dan PurchaseRequest dulu sudah cukup untuk memulai.

func (ApprovalHistory) TableName() string {
	return "approval_history"
}

type ApprovalStep struct {
	ID             uint `gorm:"primaryKey"`
	WorkflowID     uint `gorm:"not null"`
	StepNumber     int  `gorm:"not null"`
	ApproverRoleID uint `gorm:"not null"`
}

func (ApprovalStep) TableName() string {
	return "approval_steps"
}
