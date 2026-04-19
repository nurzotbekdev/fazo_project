package routes

import (
	"fazo_api/controllers"
	"fazo_api/middleware"
	"fazo_api/services"

	"github.com/gin-gonic/gin"
)

func ProductVariantRoutes(r *gin.Engine) {
	productVariantService := services.NewProductVariantService()

	productVariantController := controllers.NewProductVariantController(
		productVariantService,
	)

	r.POST("/product/variant", middleware.AuthMiddleware(), middleware.AdminOnly(), productVariantController.Create)
	r.GET("/product/variant", middleware.AuthMiddleware(), productVariantController.AllProductVariant)
	r.GET("/product/variant/:id", middleware.AuthMiddleware(), productVariantController.Detail)
	r.PUT("/product/variant/:id", middleware.AuthMiddleware(), middleware.AdminOnly(), productVariantController.UpdatedProductVariant)
	r.PATCH("/product/variant/:id", middleware.AuthMiddleware(), middleware.AdminOnly(), productVariantController.UpdatedProductVariantField)
	r.DELETE("/product/variant/:id", middleware.AuthMiddleware(), middleware.AdminOnly(), productVariantController.RemoveProductVariant)
	r.GET("/variant/search", middleware.AuthMiddleware(), productVariantController.ProductVariantSearch)
}
