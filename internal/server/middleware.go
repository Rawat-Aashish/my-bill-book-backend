package server

import (
	commonmiddleware "my-bill-book-backend/internal/common/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func registerMiddleware(router *gin.Engine) {
	router.Use(cors.New(cors.Config{
		AllowAllOrigins: true,
		AllowMethods:    []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:    []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:   []string{"Content-Length", "X-Request-ID"},
	}))
	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	router.Use(commonmiddleware.RequestID())
	router.Use(commonmiddleware.ErrorHandler())
}
