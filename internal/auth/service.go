package auth

import (
	"errors"

	"github.com/elephantatech/archive-search/internal/config"
	"github.com/elephantatech/archive-search/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrEmailTaken    = errors.New("email already in use")
	ErrUsernameTaken = errors.New("username already in use")
	ErrInvalidCreds  = errors.New("invalid email or password")
	ErrUserNotFound  = errors.New("user not found")
)

type Service struct {
	db  *gorm.DB
	cfg *config.Config
}

func NewService(db *gorm.DB, cfg *config.Config) *Service {
	return &Service{db: db, cfg: cfg}
}

type RegisterInput struct {
	Email    string `json:"email"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (s *Service) Register(input RegisterInput) (*models.User, *TokenPair, error) {
	// Check email uniqueness
	var count int64
	s.db.Model(&models.User{}).Where("email = ?", input.Email).Count(&count)
	if count > 0 {
		return nil, nil, ErrEmailTaken
	}

	// Check username uniqueness
	s.db.Model(&models.User{}).Where("username = ?", input.Username).Count(&count)
	if count > 0 {
		return nil, nil, ErrUsernameTaken
	}

	hashed, err := HashPassword(input.Password)
	if err != nil {
		return nil, nil, err
	}

	user := models.User{
		Email:          input.Email,
		Username:       input.Username,
		HashedPassword: hashed,
	}

	if err := s.db.Create(&user).Error; err != nil {
		return nil, nil, err
	}

	tokens, err := GenerateTokenPair(user.ID, s.cfg.JWTSecret, s.cfg.JWTAccessExpireMin, s.cfg.JWTRefreshExpireDays)
	if err != nil {
		return nil, nil, err
	}

	return &user, tokens, nil
}

func (s *Service) Login(input LoginInput) (*models.User, *TokenPair, error) {
	var user models.User
	if err := s.db.Where("email = ?", input.Email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, ErrInvalidCreds
		}
		return nil, nil, err
	}

	if !CheckPassword(input.Password, user.HashedPassword) {
		return nil, nil, ErrInvalidCreds
	}

	tokens, err := GenerateTokenPair(user.ID, s.cfg.JWTSecret, s.cfg.JWTAccessExpireMin, s.cfg.JWTRefreshExpireDays)
	if err != nil {
		return nil, nil, err
	}

	return &user, tokens, nil
}

func (s *Service) RefreshTokens(refreshTokenStr string) (*TokenPair, error) {
	claims, err := ValidateToken(refreshTokenStr, s.cfg.JWTSecret, RefreshToken)
	if err != nil {
		return nil, err
	}

	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return nil, err
	}

	// Verify user still exists and is active
	var user models.User
	if err := s.db.First(&user, "id = ? AND is_active = ?", userID, true).Error; err != nil {
		return nil, ErrUserNotFound
	}

	return GenerateTokenPair(user.ID, s.cfg.JWTSecret, s.cfg.JWTAccessExpireMin, s.cfg.JWTRefreshExpireDays)
}

func (s *Service) GetUser(userID uuid.UUID) (*models.User, error) {
	var user models.User
	if err := s.db.First(&user, "id = ?", userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return &user, nil
}
