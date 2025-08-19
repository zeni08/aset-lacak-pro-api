package service

import (
	"github.com/nama-anda/aset-lacak-pro-api/internal/model"
	"github.com/nama-anda/aset-lacak-pro-api/internal/repository"
)

type RequestService interface {
	CreateRequest(request model.PurchaseRequest) (model.PurchaseRequest, error)
	GetAllRequests() ([]model.PurchaseRequest, error)
	GetRequestByID(id uint) (model.PurchaseRequest, error)
	ApproveRequest(requestID uint, approverID uint) (model.PurchaseRequest, error)
	RejectRequest(requestID uint, approverID uint, comments string) (model.PurchaseRequest, error)
}

type requestService struct {
	repo         repository.RequestRepository
	approvalRepo repository.ApprovalRepository
	workflowRepo repository.WorkflowRepository
}

func NewRequestService(repo repository.RequestRepository, approvalRepo repository.ApprovalRepository, workflowRepo repository.WorkflowRepository) RequestService {
	return &requestService{repo: repo, approvalRepo: approvalRepo, workflowRepo: workflowRepo}
}

func (s *requestService) CreateRequest(request model.PurchaseRequest) (model.PurchaseRequest, error) {
	// Secara otomatis atur ke alur kerja standar
	request.WorkflowID = 1
	return s.repo.Create(request)
}

// v-- BLOK FUNGSI INI KEMUNGKINAN BESAR HILANG DI KODE ANDA --v
func (s *requestService) GetAllRequests() ([]model.PurchaseRequest, error) {
	return s.repo.FindAll()
}

func (s *requestService) GetRequestByID(id uint) (model.PurchaseRequest, error) {
	return s.repo.FindByID(id)
}

func (s *requestService) ApproveRequest(requestID uint, approverID uint) (model.PurchaseRequest, error) {
	// 1. Ambil data request yang ada
	request, err := s.repo.FindByID(requestID)
	if err != nil {
		return model.PurchaseRequest{}, err
	}

	// 2. Dapatkan total langkah persetujuan untuk alur kerja ini
	totalSteps, err := s.workflowRepo.GetTotalSteps(request.WorkflowID)
	if err != nil {
		return model.PurchaseRequest{}, err
	}

	// 3. Logika untuk memajukan alur kerja
	isFinalStep := int64(request.CurrentStep) == totalSteps
	if isFinalStep {
		request.Status = "APPROVED"
	} else {
		request.CurrentStep += 1
		// Status tetap PENDING karena belum selesai semua
	}

	// 4. Simpan perubahan pada request (status & current_step)
	updatedRequest, err := s.repo.Update(request)
	if err != nil {
		return model.PurchaseRequest{}, err
	}

	// 5. Buat catatan histori persetujuan
	history := model.ApprovalHistory{
		RequestID:      requestID,
		ApproverUserID: approverID,
		Decision:       "APPROVED",
		StepNumber:     request.CurrentStep - 1, // Mencatat step yang baru saja selesai
	}
	if !isFinalStep {
		history.StepNumber = request.CurrentStep - 1
	} else {
		history.StepNumber = request.CurrentStep
	}

	if err := s.approvalRepo.CreateHistory(history); err != nil {
		return model.PurchaseRequest{}, err
	}

	return updatedRequest, nil
}

func (s *requestService) RejectRequest(requestID uint, approverID uint, comments string) (model.PurchaseRequest, error) {
	// Ambil data request yang ada
	request, err := s.repo.FindByID(requestID)
	if err != nil {
		return model.PurchaseRequest{}, err
	}

	// Ubah status
	request.Status = "REJECTED"

	// Simpan perubahan status
	updatedRequest, err := s.repo.Update(request)
	if err != nil {
		return model.PurchaseRequest{}, err
	}

	// Buat catatan histori
	history := model.ApprovalHistory{
		RequestID:      requestID,
		ApproverUserID: approverID,
		Decision:       "REJECTED",
		Comments:       comments, // Tambahkan alasan penolakan
		StepNumber:     request.CurrentStep,
	}
	if err := s.approvalRepo.CreateHistory(history); err != nil {
		return model.PurchaseRequest{}, err
	}

	return updatedRequest, nil
}
