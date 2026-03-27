package middleware

import (
	"net/http"

	"my-bill-book-backend/internal/common/response"

	"github.com/gin-gonic/gin"
)

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) == 0 {
			return
		}

		response.Error(c, http.StatusInternalServerError, "Request failed")
	}
}
