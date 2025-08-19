package handler

import (
	"errors"
	"net/http"
	"strconv"

	"gorm.io/gorm"

	"github.com/gin-gonic/gin"
	"github.com/nama-anda/aset-lacak-pro-api/internal/model"
	"github.com/nama-anda/aset-lacak-pro-api/internal/service"
)

type RequestHandler struct {
	svc service.RequestService
}

type rejectionInput struct {
	Comments string `json:"comments" binding:"required"`
}

func NewRequestHandler(svc service.RequestService) *RequestHandler {
	return &RequestHandler{svc: svc}
}

func (h *RequestHandler) CreateRequest(c *gin.Context) {
	var req model.PurchaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Ambil userID dari context yang sudah diisi oleh middleware
	userID, exists := c.Get("userID")
	if !exists {
		// Ini seharusnya tidak terjadi jika middleware bekerja dengan baik
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	// Set ID pemohon berdasarkan pengguna yang login
	req.RequesterUserID = userID.(uint)

	createdRequest, err := h.svc.CreateRequest(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create request"})
		return
	}

	c.JSON(http.StatusCreated, createdRequest)
}

// Fungsi baru untuk mendapatkan semua request
func (h *RequestHandler) GetAllRequests(c *gin.Context) {
	requests, err := h.svc.GetAllRequests()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve requests"})
		return
	}
	c.JSON(http.StatusOK, requests)
}

func (h *RequestHandler) GetRequestByID(c *gin.Context) {
	// Ambil ID dari parameter URL, contoh: /requests/1 -> id = "1"
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
		return
	}

	request, err := h.svc.GetRequestByID(uint(id))
	if err != nil {
		// Jika error karena data tidak ditemukan, beri status 404
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Request not found"})
			return
		}
		// Untuk error lainnya
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve request"})
		return
	}

	c.JSON(http.StatusOK, request)
}

func (h *RequestHandler) ApproveRequest(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
		return
	}

	// Untuk sekarang, ID approver kita hardcode. Nanti diambil dari token.
	approverID := uint(3) // Anggap saja ID 2 adalah seorang manajer

	updatedRequest, err := h.svc.ApproveRequest(uint(id), approverID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Request not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to approve request"})
		return
	}

	c.JSON(http.StatusOK, updatedRequest)
}

func (h *RequestHandler) RejectRequest(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
		return
	}

	var input rejectionInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Comments are required"})
		return
	}

	// Hardcode ID approver
	approverID := uint(2)

	updatedRequest, err := h.svc.RejectRequest(uint(id), approverID, input.Comments)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Request not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to reject request"})
		return
	}

	c.JSON(http.StatusOK, updatedRequest)
}

