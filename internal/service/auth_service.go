package service

import (
	"errors"
	"fmt"
	"mime/multipart"
	"net/mail"
	"regexp"
	"strings"
	"time"

	commonauth "my-bill-book-backend/internal/common/auth"
	commonerrors "my-bill-book-backend/internal/common/errors"
	"my-bill-book-backend/internal/config"
	"my-bill-book-backend/internal/dto"
	"my-bill-book-backend/internal/model"
	"my-bill-book-backend/internal/storage"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var (
	businessNameRegex = regexp.MustCompile(`^[A-Za-z0-9 ]+$`)
	phoneRegex        = regexp.MustCompile(`^91\d{10}$`)
	uppercaseRegex    = regexp.MustCompile(`[A-Z]`)
	lowercaseRegex    = regexp.MustCompile(`[a-z]`)
	specialCharRegex  = regexp.MustCompile(`[^A-Za-z0-9]`)
)

type AuthService struct {
	db      *gorm.DB
	cfg     config.JWTConfig
	storage *storage.LocalStorageService
}

func NewAuthService(db *gorm.DB, cfg config.JWTConfig, storageService *storage.LocalStorageService) *AuthService {
	return &AuthService{
		db:      db,
		cfg:     cfg,
		storage: storageService,
	}
}

func (s *AuthService) Signup(request dto.SignupRequest) (dto.AuthResponse, string, error) {
	normalizedEmail := strings.ToLower(strings.TrimSpace(request.Email))
	normalizedBusinessName := strings.TrimSpace(request.BusinessName)
	normalizedContactNumbers := normalizeContactNumbers(request.ContactNumbers)
	request.ContactNumbers = normalizedContactNumbers

	errorMessage := validateSignupRequest(request, normalizedBusinessName, normalizedEmail)
	if errorMessage != "" {
		return dto.AuthResponse{}, errorMessage, nil
	}

	existingUser, err := s.findUserByEmail(normalizedEmail)
	if err != nil {
		return dto.AuthResponse{}, "", err
	}
	if existingUser != nil {
		return dto.AuthResponse{}, "Email is already registered", nil
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		return dto.AuthResponse{}, "", err
	}

	user := model.User{
		BusinessName: normalizedBusinessName,
		Email:        normalizedEmail,
		Password:     string(passwordHash),
		PhoneNumber1: request.ContactNumbers[0],
	}

	if len(request.ContactNumbers) > 1 {
		user.PhoneNumber2 = &request.ContactNumbers[1]
	}

	response, err := s.createUserTokenResponse(&user)
	if err != nil {
		return dto.AuthResponse{}, "", err
	}

	return response, "", nil
}

func (s *AuthService) Login(request dto.LoginRequest) (dto.AuthResponse, string, error) {
	normalizedEmail := strings.ToLower(strings.TrimSpace(request.Email))
	errorMessage := validateLoginRequest(request, normalizedEmail)
	if errorMessage != "" {
		return dto.AuthResponse{}, errorMessage, nil
	}

	user, err := s.findUserByEmail(normalizedEmail)
	if err != nil {
		return dto.AuthResponse{}, "", err
	}
	if user == nil {
		return dto.AuthResponse{}, "", commonerrors.ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(request.Password)); err != nil {
		return dto.AuthResponse{}, "", commonerrors.ErrInvalidCredentials
	}

	response, err := s.createTokenForUser(user)
	if err != nil {
		return dto.AuthResponse{}, "", err
	}

	return response, "", nil
}

func (s *AuthService) Logout(tokenID string) error {
	var authToken model.AuthToken
	err := s.db.Where("token_id = ?", tokenID).First(&authToken).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return commonerrors.ErrTokenNotFound
		}
		return err
	}

	if authToken.RevokedAt != nil {
		return nil
	}

	now := time.Now().UTC()
	return s.db.Model(&authToken).Updates(map[string]interface{}{
		"revoked_at": now,
		"updated_at": now,
	}).Error
}

func (s *AuthService) ValidateToken(tokenString string) (*commonauth.Claims, error) {
	claims, err := commonauth.ParseToken(tokenString, s.cfg)
	if err != nil {
		return nil, commonerrors.ErrInvalidToken
	}

	var authToken model.AuthToken
	err = s.db.Where("token_id = ?", claims.ID).First(&authToken).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, commonerrors.ErrTokenNotFound
		}
		return nil, err
	}

	if authToken.RevokedAt != nil {
		return nil, commonerrors.ErrTokenRevoked
	}

	if authToken.ExpiresAt.Before(time.Now().UTC()) {
		return nil, commonerrors.ErrInvalidToken
	}

	return claims, nil
}

func (s *AuthService) createUserTokenResponse(user *model.User) (dto.AuthResponse, error) {
	now := time.Now().UTC()
	user.CreatedAt = &now
	user.UpdatedAt = &now

	if err := s.db.Create(user).Error; err != nil {
		return dto.AuthResponse{}, err
	}

	return s.createTokenForUser(user)
}

func (s *AuthService) createTokenForUser(user *model.User) (dto.AuthResponse, error) {
	tokenID := uuid.NewString()
	tokenData, err := commonauth.GenerateToken(user.ID, tokenID, s.cfg)
	if err != nil {
		return dto.AuthResponse{}, err
	}

	now := time.Now().UTC()
	authToken := model.AuthToken{
		UserID:    user.ID,
		TokenID:   tokenData.TokenID,
		ExpiresAt: tokenData.ExpiresAt,
		CreatedAt: &now,
		UpdatedAt: &now,
	}

	if err := s.db.Create(&authToken).Error; err != nil {
		return dto.AuthResponse{}, err
	}

	return dto.AuthResponse{
		Token:     tokenData.Token,
		ExpiresAt: tokenData.ExpiresAt,
		User: dto.AuthUserResponse{
			ID:           user.ID,
			BusinessName: user.BusinessName,
			Email:        user.Email,
			PhoneNumber1: user.PhoneNumber1,
			PhoneNumber2: user.PhoneNumber2,
			ImageURL:     user.ImageURL,
		},
	}, nil
}

func (s *AuthService) UploadBusinessImage(userID uint, fileHeader *multipart.FileHeader) (dto.AuthUserResponse, string, error) {
	if message := s.storage.ValidateImageHeader(fileHeader); message != "" {
		return dto.AuthUserResponse{}, message, nil
	}

	var user model.User
	if err := s.db.Where("id = ?", userID).First(&user).Error; err != nil {
		return dto.AuthUserResponse{}, "", err
	}

	directory := fmt.Sprintf("businesses/%d", userID)
	relativeURL, err := s.storage.SaveImage(fileHeader, directory, storage.UniquePrefix("business"))
	if err != nil {
		return dto.AuthUserResponse{}, "", err
	}

	oldImageURL := user.ImageURL
	now := time.Now().UTC()
	if err := s.db.Model(&user).Updates(map[string]interface{}{
		"image_url":  relativeURL,
		"updated_at": now,
	}).Error; err != nil {
		_ = s.storage.DeleteFile(relativeURL)
		return dto.AuthUserResponse{}, "", err
	}

	if oldImageURL != nil {
		_ = s.storage.DeleteFile(*oldImageURL)
	}

	return dto.AuthUserResponse{
		ID:           user.ID,
		BusinessName: user.BusinessName,
		Email:        user.Email,
		PhoneNumber1: user.PhoneNumber1,
		PhoneNumber2: user.PhoneNumber2,
		ImageURL:     &relativeURL,
	}, "", nil
}

func (s *AuthService) findUserByEmail(email string) (*model.User, error) {
	var user model.User
	err := s.db.Where("email = ?", email).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return &user, nil
}

func validateSignupRequest(request dto.SignupRequest, businessName string, email string) string {
	errorMessage := ""

	if businessName == "" {
		return "Business name is required"
	} else {
		if len(businessName) > 255 {
			return "Business name must be 255 characters or fewer"
		} else if !businessNameRegex.MatchString(businessName) {
			return "Business name may contain only letters, numbers, and spaces"
		}
	}

	if email == "" {
		return "Email is required"
	} else if _, err := mail.ParseAddress(email); err != nil {
		return "Email is invalid"
	}

	if request.Password == "" {
		return "Password is required"
	} else if passwordError := validatePassword(request.Password); passwordError != "" {
		return passwordError
	}

	if len(request.ContactNumbers) == 0 || len(request.ContactNumbers) > 2 {
		return "Provide at least 1 and at most 2 contact numbers"
	} else {
		for _, number := range request.ContactNumbers {
			if !phoneRegex.MatchString(strings.TrimSpace(number)) {
				return "Contact number must be in 91XXXXXXXXXX format"
			}
		}
	}

	return errorMessage
}

func validateLoginRequest(request dto.LoginRequest, email string) string {
	errorMessage := ""

	if email == "" {
		return "Email is required"
	} else if _, err := mail.ParseAddress(email); err != nil {
		return "Email is invalid"
	}

	if strings.TrimSpace(request.Password) == "" {
		return "Password is required"
	}

	return errorMessage
}

func validatePassword(password string) string {
	if len(password) < 8 {
		return "Password must be at least 8 characters long"
	}
	if !uppercaseRegex.MatchString(password) {
		return "Password must contain at least one uppercase letter"
	}
	if !lowercaseRegex.MatchString(password) {
		return "Password must contain at least one lowercase letter"
	}
	if !specialCharRegex.MatchString(password) {
		return "Password must contain at least one special character"
	}

	return ""
}

func normalizeContactNumbers(numbers []string) []string {
	normalizedNumbers := make([]string, 0, len(numbers))

	for _, number := range numbers {
		normalizedNumbers = append(normalizedNumbers, strings.TrimSpace(number))
	}

	return normalizedNumbers
}
