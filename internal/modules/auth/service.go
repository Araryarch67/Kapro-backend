package auth

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/Araryarch67/Kapro-backend/internal/models"
	"github.com/Araryarch67/Kapro-backend/internal/shared/response"
	"github.com/Araryarch67/Kapro-backend/internal/shared/token"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const (
	BcryptCost = 12
	TokenTTL   = 8 * time.Hour
)

var ErrInvalidCredentials = response.New(http.StatusUnauthorized, "KREDENSIAL_SALAH", "username atau kata sandi salah")

var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("dummy"), BcryptCost)

type Service struct {
	DB     *gorm.DB
	Issuer token.Issuer
}

func (s *Service) Login(ctx context.Context, req LoginRequest) (*LoginResponse, error) {
	if req.Username == "" || req.Password == "" {
		return nil, response.Validation("username dan password wajib diisi", nil)
	}
	var u models.Pengguna
	err := s.DB.WithContext(ctx).Where("username = ?", req.Username).Take(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(req.Password))
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, err
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.Password)) != nil {
		return nil, ErrInvalidCredentials
	}
	tok, err := s.Issuer.Sign(token.User{ID: u.ID, Role: u.Peran, Code: u.Username}, TokenTTL)
	if err != nil {
		return nil, err
	}
	return &LoginResponse{Token: tok, TokenType: "Bearer", ExpiresAt: time.Now().Add(TokenTTL), User: u}, nil
}

func EnsureKoordinator(db *gorm.DB, password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), BcryptCost)
	if err != nil {
		return err
	}
	return db.Exec(`INSERT INTO pengguna (username, password_hash, peran, nama)
		VALUES ('koordinator', ?, 'koordinator', 'Koordinator Capstone')
		ON CONFLICT (username) DO NOTHING`, string(hash)).Error
}
