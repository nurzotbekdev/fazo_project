package routes

import (
	"fazo_api/controllers"
	"fazo_api/middleware"
	"fazo_api/services"

	"github.com/gin-gonic/gin"
)

func CouponRoutes(r *gin.Engine) {
	couponService := services.NewCouponService()

	couponController := controllers.NewCouponController(couponService)

	r.POST("/coupon", middleware.AuthMiddleware(), middleware.AdminOnly(), couponController.Create)
	r.GET("/coupon", middleware.AuthMiddleware(), middleware.AdminOnly(), couponController.AdminGetCoupon)
	r.GET("/coupon/:id", middleware.AuthMiddleware(), middleware.AdminOnly(), couponController.AdminDetail)
	r.PUT("/coupon/:id", middleware.AuthMiddleware(), middleware.AdminOnly(), couponController.UpdateCoupon)
	r.PATCH("/coupon/:id", middleware.AuthMiddleware(), middleware.AdminOnly(), couponController.UpdateCouponField)
	r.DELETE("/coupon/:id", middleware.AuthMiddleware(), middleware.AdminOnly(), couponController.RemoveCoupon)
	r.GET("/coupon/available", middleware.AuthMiddleware(), couponController.AllCouponPublic)
}
