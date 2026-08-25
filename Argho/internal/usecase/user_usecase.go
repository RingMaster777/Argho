package usecase

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/rashik-mahmud/argho/internal/config"
	"github.com/rashik-mahmud/argho/internal/domain"
	apperrors "github.com/rashik-mahmud/argho/pkg/errors"
)

// UserUsecase handles user-related business logic
type UserUsecase struct {
	userRepo domain.UserRepository
	cfg      *config.Config
}

// NewUserUsecase creates a new user usecase
func NewUserUsecase(userRepo domain.UserRepository, cfg *config.Config) *UserUsecase {
	return &UserUsecase{
		userRepo: userRepo,
		cfg:      cfg,
	}
}

// Register registers a new user
func (uc *UserUsecase) Register(ctx context.Context, req domain.RegisterRequest) (*domain.UserResponse, error) {
	// Check if user already exists
	existingUser, err := uc.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, apperrors.NewInternalError("Failed to check existing user", err)
	}
	if existingUser != nil {
		return nil, apperrors.NewDuplicateError("User with this email already exists")
	}

	// Hash password
	hashedPassword := hashPassword(req.Password)

	// Create user
	user := domain.NewUser(req, hashedPassword)
	if err := uc.userRepo.Create(ctx, user); err != nil {
		return nil, apperrors.NewInternalError("Failed to register user", err)
	}

	return user.ToResponse(), nil
}

// Login authenticates a user and returns a JWT token
func (uc *UserUsecase) Login(ctx context.Context, req domain.LoginRequest) (*domain.LoginResponse, error) {
	// Get user by email
	user, err := uc.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, apperrors.NewInternalError("Failed to get user", err)
	}
	if user == nil {
		return nil, apperrors.NewUnauthorizedError("Invalid email or password")
	}

	// Verify password
	if !verifyPassword(user.Password, req.Password) {
		return nil, apperrors.NewUnauthorizedError("Invalid email or password")
	}

	// Generate JWT token
	token, err := uc.generateToken(user.ID, user.Email, user.Role)
	if err != nil {
		return nil, apperrors.NewInternalError("Failed to generate token", err)
	}

	return &domain.LoginResponse{
		Token: token,
		User:  user.ToResponse(),
	}, nil
}

// GetUser retrieves a user by ID
func (uc *UserUsecase) GetUser(ctx context.Context, userID string) (*domain.UserResponse, error) {
	user, err := uc.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, apperrors.NewInternalError("Failed to get user", err)
	}
	if user == nil {
		return nil, apperrors.NewNotFoundError("User not found")
	}

	return user.ToResponse(), nil
}

// GetAllUsers retrieves all users with pagination
func (uc *UserUsecase) GetAllUsers(ctx context.Context, limit, offset int) ([]*domain.UserResponse, int64, error) {
	users, total, err := uc.userRepo.GetAll(ctx, limit, offset)
	if err != nil {
		return nil, 0, apperrors.NewInternalError("Failed to get users", err)
	}

	responses := make([]*domain.UserResponse, len(users))
	for i, user := range users {
		responses[i] = user.ToResponse()
	}

	return responses, total, nil
}

// Helper functions

func hashPassword(password string) string {
	hash := sha256.Sum256([]byte(password))
	return hex.EncodeToString(hash[:])
}

func verifyPassword(hashedPassword, password string) bool {
	hash := sha256.Sum256([]byte(password))
	return hex.EncodeToString(hash[:]) == hashedPassword
}

func (uc *UserUsecase) generateToken(userID, email, role string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"email":   email,
		"role":    role,
		"exp":     time.Now().Add(time.Hour * time.Duration(uc.cfg.JWT.TTL)).Unix(),
		"iat":     time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(uc.cfg.JWT.Secret))
}
