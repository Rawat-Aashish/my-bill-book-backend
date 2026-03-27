package middleware

import (
	"net/http"
	"strings"

	commonerrors "my-bill-book-backend/internal/common/errors"
	"my-bill-book-backend/internal/common/response"
	"my-bill-book-backend/internal/service"

	"github.com/gin-gonic/gin"
)

const (
	TokenIDKey = "token_id"
	UserIDKey  = "user_id"
)

func AuthMiddleware(authService *service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.Error(c, http.StatusUnauthorized, "Authorization header is required")
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
			response.Error(c, http.StatusUnauthorized, "Authorization header must be in Bearer token format")
			c.Abort()
			return
		}

		claims, err := authService.ValidateToken(strings.TrimSpace(parts[1]))
		if err != nil {
			status := http.StatusUnauthorized
			if err != commonerrors.ErrInvalidToken && err != commonerrors.ErrTokenRevoked && err != commonerrors.ErrTokenNotFound {
				status = http.StatusInternalServerError
			}

			if status == http.StatusInternalServerError {
				response.Error(c, status, "Authorization failed")
			} else {
				response.Error(c, status, "Unauthorized")
			}
			c.Abort()
			return
		}

		c.Set(TokenIDKey, claims.ID)
		c.Set(UserIDKey, claims.UserID)
		c.Next()
	}
}
