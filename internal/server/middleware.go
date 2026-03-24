package server

import (
	commonmiddleware "my-bill-book-backend/internal/common/middleware"

	"github.com/gin-gonic/gin"
)

func registerMiddleware(router *gin.Engine) {
	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	router.Use(commonmiddleware.RequestID())
	router.Use(commonmiddleware.ErrorHandler())
}
