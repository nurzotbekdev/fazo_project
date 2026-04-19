package routes

import (
	"fazo_api/controllers"
	"fazo_api/middleware"
	"fazo_api/services"

	"github.com/gin-gonic/gin"
)

func BannerRoutes(r *gin.Engine) {
	bannerService := services.NewBannerService()

	bannerController := controllers.NewBannerController(bannerService)

	r.POST("/banner", middleware.AuthMiddleware(), middleware.AdminOnly(), bannerController.Create)
	r.GET("/banner", middleware.AuthMiddleware(), bannerController.AllBanner)
	r.PATCH("/banner/:id", middleware.AuthMiddleware(), middleware.AdminOnly(), bannerController.UpdateBannerField)
	r.DELETE("/banner/:id", middleware.AuthMiddleware(), middleware.AdminOnly(), bannerController.RemoveBanner)
}
