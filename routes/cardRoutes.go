package routes

import (
	"fazo_api/controllers"
	"fazo_api/middleware"
	"fazo_api/services"

	"github.com/gin-gonic/gin"
)

func CartRoutes(r *gin.Engine) {
	cartService := services.NewCartService()

	cartController := controllers.NewCartController(
		cartService,
	)

	r.POST("/cart", middleware.AuthMiddleware(), cartController.Create)
	r.GET("/cart", middleware.AuthMiddleware(), cartController.AllCard)
	r.PUT("/cart/item/:id", middleware.AuthMiddleware(), cartController.UpdateCardItem)
	r.DELETE("/cart/item/:id", middleware.AuthMiddleware(), cartController.RemoveCartItem)
}
