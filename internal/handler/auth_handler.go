package handler

import (
	"net/http"

	commonerrors "my-bill-book-backend/internal/common/errors"
	"my-bill-book-backend/internal/common/response"
	"my-bill-book-backend/internal/dto"
	"my-bill-book-backend/internal/service"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

func (h *AuthHandler) Signup(c *gin.Context) {
	var request dto.SignupRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	authResponse, errorMessage, err := h.authService.Signup(request)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Signup failed")
		return
	}
	if len(errorMessage) > 0 {
		response.Error(c, http.StatusBadRequest, errorMessage)
		return
	}

	response.Success(c, http.StatusCreated, "Signup successful", authResponse)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var request dto.LoginRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	authResponse, errorMessage, err := h.authService.Login(request)
	if err != nil {
		if err == commonerrors.ErrInvalidCredentials {
			response.Error(c, http.StatusUnauthorized, "Invalid credentials")
			return
		}

		response.Error(c, http.StatusInternalServerError, "Login failed")
		return
	}
	if errorMessage != "" {
		response.Error(c, http.StatusBadRequest, errorMessage)
		return
	}

	response.Success(c, http.StatusOK, "Login successful", authResponse)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	tokenIDValue, exists := c.Get("token_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	tokenID, ok := tokenIDValue.(string)
	if !ok || tokenID == "" {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	if err := h.authService.Logout(tokenID); err != nil {
		if err == commonerrors.ErrTokenNotFound || err == commonerrors.ErrInvalidToken {
			response.Error(c, http.StatusUnauthorized, "Unauthorized")
			return
		}

		response.Error(c, http.StatusInternalServerError, "Logout failed")
		return
	}

	response.Success(c, http.StatusOK, "Logout successful", nil)
}

func (h *AuthHandler) UploadBusinessImage(c *gin.Context) {
	userID, ok := getUserIDFromContext(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	fileHeader, err := c.FormFile("image")
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Image file is required")
		return
	}

	user, message, serviceErr := h.authService.UploadBusinessImage(userID, fileHeader)
	if serviceErr != nil {
		response.Error(c, http.StatusInternalServerError, "Business image upload failed")
		return
	}
	if message != "" {
		response.Error(c, http.StatusBadRequest, message)
		return
	}

	response.Success(c, http.StatusOK, "Business image uploaded successfully", user)
}
