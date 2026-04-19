package routes

import (
	"fazo_api/controllers"
	"fazo_api/middleware"
	"fazo_api/services"

	"github.com/gin-gonic/gin"
)

func ProductRoutes(r *gin.Engine) {
	productService := services.NewProductService()

	productController := controllers.NewProductController(
		productService,
	)

	r.POST("/product", middleware.AuthMiddleware(), middleware.AdminOnly(), productController.Create)
	r.GET("/product", middleware.AuthMiddleware(), productController.AllProduct)
	r.GET("/product/:id", middleware.AuthMiddleware(), productController.Detail)
	r.PUT("/product/:id", middleware.AuthMiddleware(), middleware.AdminOnly(), productController.UpdatedProduct)
	r.PATCH("/product/:id", middleware.AuthMiddleware(), middleware.AdminOnly(), productController.UpdatedProductField)
	r.DELETE("/product/:id", middleware.AuthMiddleware(), middleware.AdminOnly(), productController.RemoveProduct)
}
