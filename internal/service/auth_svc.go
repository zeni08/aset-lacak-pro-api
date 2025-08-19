package service

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/nama-anda/aset-lacak-pro-api/internal/model"
	"github.com/nama-anda/aset-lacak-pro-api/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

// AuthService adalah interface untuk logika otentikasi
type AuthService interface {
	RegisterUser(userInput model.User) (model.User, error)
	Login(email, password string) (string, error)
}

type authService struct {
	userRepo  repository.UserRepository
	jwtSecret string // Tambahkan ini untuk menyimpan secret key
}

// NewAuthService adalah constructor untuk authService
// Perbarui untuk menerima jwtSecret
func NewAuthService(userRepo repository.UserRepository, jwtSecret string) AuthService {
	return &authService{userRepo: userRepo, jwtSecret: jwtSecret}
}

// RegisterUser menghash password dan menyimpan user baru
func (s *authService) RegisterUser(userInput model.User) (model.User, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(userInput.PasswordHash), bcrypt.DefaultCost)
	if err != nil {
		return userInput, err
	}
	userInput.PasswordHash = string(hashedPassword)

	newUser, err := s.userRepo.CreateUser(userInput)
	if err != nil {
		return newUser, err
	}
	return newUser, nil
}

// Login memvalidasi user dan mengembalikan token jika berhasil
func (s *authService) Login(email, password string) (string, error) {
	// 1. Cari user berdasarkan email
	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		return "", errors.New("user not found")
	}

	// 2. Bandingkan password yang diberikan dengan hash di database
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		// Jika error, berarti password salah
		return "", errors.New("invalid password")
	}

	// 3. Jika password benar, buat token JWT
	claims := jwt.MapClaims{
		"user_id": user.ID,
		"role_id": user.RoleID,
		"exp":     time.Now().Add(time.Hour * 24).Unix(), // Token berlaku selama 24 jam
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Gunakan secret key dari service, bukan hardcode
	signedToken, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return "", err
	}

	return signedToken, nil
}
