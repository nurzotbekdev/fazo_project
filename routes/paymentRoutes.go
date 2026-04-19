package routes

import (
	"fazo_api/controllers"
	"fazo_api/middleware"
	"fazo_api/services"

	"github.com/gin-gonic/gin"
)

func PaymentRoutes(r *gin.Engine) {
	paymentService := services.NewPaymentService()

	paymentController := controllers.NewPaymentController(paymentService)

	r.POST("/payment", middleware.AuthMiddleware(), paymentController.Create)
	r.GET("/payment", middleware.AuthMiddleware(), paymentController.MyPayment)
	r.GET("/payment/:id", middleware.AuthMiddleware(), middleware.AdminOnly(), paymentController.Detail)
	r.PATCH("/payment/:id", middleware.AuthMiddleware(), middleware.AdminOnly(), paymentController.UpdatePaymentStatus)
}
