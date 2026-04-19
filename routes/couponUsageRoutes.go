package routes

import (
	"fazo_api/controllers"
	"fazo_api/middleware"
	"fazo_api/services"

	"github.com/gin-gonic/gin"
)

func CouponUsageRoutes(r *gin.Engine) {
	couponUsageService := services.NewCouponUsageService()

	couponUsageController := controllers.NewCouponUsageController(couponUsageService)

	r.POST("/coupons/apply", middleware.AuthMiddleware(), couponUsageController.Create)
}
