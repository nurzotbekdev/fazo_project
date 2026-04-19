package routes

import (
	"fazo_api/controllers"
	"fazo_api/middleware"
	"fazo_api/services"

	"github.com/gin-gonic/gin"
)

func OrderRoutes(r *gin.Engine) {
	orderService := services.NewOrderService()

	orderController := controllers.NewOrderController(orderService)

	r.POST("/order", middleware.AuthMiddleware(), orderController.Create)
	r.GET("/order", middleware.AuthMiddleware(), orderController.AllOrder)
	r.PATCH("/order/:id/status", middleware.AuthMiddleware(), middleware.AdminOnly(), orderController.UpdateOrderStatus)
	r.PATCH("/order/item/:id", middleware.AuthMiddleware(), orderController.UpdateOrderItem)
	r.DELETE("/order/item/:id", middleware.AuthMiddleware(), orderController.RemoveOrderItem)
}
