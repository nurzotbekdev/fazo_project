package routes

import (
	"fazo_api/controllers"
	"fazo_api/middleware"
	"fazo_api/services"

	"github.com/gin-gonic/gin"
)

func ProductImageRoutes(r *gin.Engine) {
	productImageService := services.NewProductImageService()

	productImageController := controllers.NewProductImageController(
		productImageService,
	)

	r.POST("/product/image", middleware.AuthMiddleware(), middleware.AdminOnly(), productImageController.Create)
	r.GET("/product/image", middleware.AuthMiddleware(), productImageController.AllProductImage)
	r.GET("/product/image/:id", middleware.AuthMiddleware(), productImageController.Detail)
	r.PUT("/product/image/:id", middleware.AuthMiddleware(), middleware.AdminOnly(), productImageController.UpdatedProductImage)
	r.DELETE("/product/image/:id", middleware.AuthMiddleware(), middleware.AdminOnly(), productImageController.RemoveProductImage)
}
