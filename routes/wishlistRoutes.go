package routes

import (
	"fazo_api/controllers"
	"fazo_api/middleware"
	"fazo_api/services"

	"github.com/gin-gonic/gin"
)

func WishlistRoutes(r *gin.Engine) {
	wishlistService := services.NewWishlistService()

	wishlistController := controllers.NewWishlistController(
		wishlistService,
	)

	r.POST("/wishlist", middleware.AuthMiddleware(), wishlistController.Create)
	r.GET("/wishlist", middleware.AuthMiddleware(), wishlistController.AllWishlist)
	r.DELETE("/wishlist/item/:id", middleware.AuthMiddleware(), wishlistController.RemoveWishlistItem)
}
