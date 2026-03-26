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
		response.Error(c, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	authResponse, fieldErrors, err := h.authService.Signup(request)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "failed to create account", err.Error())
		return
	}
	if len(fieldErrors) > 0 {
		response.ValidationError(c, http.StatusBadRequest, "validation failed", fieldErrors)
		return
	}

	response.Success(c, http.StatusCreated, "signup successful", authResponse)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var request dto.LoginRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	authResponse, fieldErrors, err := h.authService.Login(request)
	if err != nil {
		if err == commonerrors.ErrInvalidCredentials {
			response.Error(c, http.StatusUnauthorized, "login failed", err.Error())
			return
		}

		response.Error(c, http.StatusInternalServerError, "failed to login", err.Error())
		return
	}
	if len(fieldErrors) > 0 {
		response.ValidationError(c, http.StatusBadRequest, "validation failed", fieldErrors)
		return
	}

	response.Success(c, http.StatusOK, "login successful", authResponse)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	tokenIDValue, exists := c.Get("token_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "logout failed", "missing token context")
		return
	}

	tokenID, ok := tokenIDValue.(string)
	if !ok || tokenID == "" {
		response.Error(c, http.StatusUnauthorized, "logout failed", "invalid token context")
		return
	}

	if err := h.authService.Logout(tokenID); err != nil {
		if err == commonerrors.ErrTokenNotFound || err == commonerrors.ErrInvalidToken {
			response.Error(c, http.StatusUnauthorized, "logout failed", err.Error())
			return
		}

		response.Error(c, http.StatusInternalServerError, "failed to logout", err.Error())
		return
	}

	response.Success(c, http.StatusOK, "logout successful", dto.LogoutResponse{
		Message: "Current token has been revoked",
	})
}
