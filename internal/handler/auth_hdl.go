package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nama-anda/aset-lacak-pro-api/internal/model"
	"github.com/nama-anda/aset-lacak-pro-api/internal/service"
)

type AuthHandler struct {
	authSvc service.AuthService
}

func NewAuthHandler(authSvc service.AuthService) *AuthHandler {
	return &AuthHandler{authSvc: authSvc}
}

// Definisikan struct untuk input registrasi
type registerInput struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	RoleID   uint   `json:"role_id" binding:"required"`
}

func (h *AuthHandler) Register(c *gin.Context) {
	var input registerInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	newUser := model.User{
		Name:         input.Name,
		Email:        input.Email,
		PasswordHash: input.Password, // Kita kirim password mentah, service yang akan hash
		RoleID:       input.RoleID,
	}

	createdUser, err := h.authSvc.RegisterUser(newUser)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to register user"})
		return
	}

	// Jangan kirim hash password ke client
	createdUser.PasswordHash = ""

	c.JSON(http.StatusCreated, createdUser)
}

type loginInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// v-- TAMBAHKAN FUNGSI BARU DI SINI --v
func (h *AuthHandler) Login(c *gin.Context) {
	var input loginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	token, err := h.authSvc.Login(input.Email, input.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": token})
}
