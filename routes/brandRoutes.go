package routes

import (
	"fazo_api/controllers"
	"fazo_api/middleware"
	"fazo_api/services"

	"github.com/gin-gonic/gin"
)

func BrandRoutes(r *gin.Engine) {
	brandService := services.NewBrandService()
	brandController := controllers.NewBrandController(brandService)

	r.POST("/brand", middleware.AuthMiddleware(), middleware.AdminOnly(), brandController.Create)
	r.GET("/brand", middleware.AuthMiddleware(), brandController.AllBrand)
	r.GET("/brand/:id", middleware.AuthMiddleware(), brandController.Detail)
	r.PUT("/brand/:id", middleware.AuthMiddleware(), middleware.AdminOnly(), brandController.UpdatedBrand)
	r.PATCH("/brand/:id", middleware.AuthMiddleware(), middleware.AdminOnly(), brandController.UpdatedBrandField)
	r.DELETE("/brand/:id", middleware.AuthMiddleware(), middleware.AdminOnly(), brandController.RemoveBrand)
}
