package routes

import (
	"fazo_api/controllers"
	"fazo_api/middleware"
	"fazo_api/services"

	"github.com/gin-gonic/gin"
)

func UserAddressRoutes(r *gin.Engine) {
	userAddressService := services.NewUserAddressServices()

	userAddresController := controllers.NewUserAddressController(
		userAddressService,
	)

	r.POST("/addresses", middleware.AuthMiddleware(), userAddresController.Create)
	r.GET("/addresses", middleware.AuthMiddleware(), userAddresController.MyAddresses)
	r.GET("/address/:id", middleware.AuthMiddleware(), userAddresController.MyAddress)
	r.PUT("/address/:id", middleware.AuthMiddleware(), userAddresController.UpdateAddress)
	r.PATCH("/address/:id", middleware.AuthMiddleware(), userAddresController.UpdateAddressField)
	r.DELETE("/address/:id", middleware.AuthMiddleware(), userAddresController.RemoveAddress)
}
