package routes

import (
	"fazo_api/controllers"
	"fazo_api/middleware"
	"fazo_api/services"

	"github.com/gin-gonic/gin"
)

func UserRoutes(r *gin.Engine) {
	userService := services.NewUserServices()

	userController := controllers.NewUserController(
		userService,
	)

	r.POST("/register", userController.Register)
	r.POST("/login", userController.Login)
	r.POST("/refresh", userController.RefreshToken)
	r.GET("/profile", middleware.AuthMiddleware(), userController.MyProfile)
	r.POST("/admin", middleware.AuthMiddleware(), middleware.AdminOnly(), userController.CreateAdmin)
	r.PUT("/profile", middleware.AuthMiddleware(), userController.UpdateUser)
	r.PATCH("/profile", middleware.AuthMiddleware(), userController.UpdateProfileFiled)
	r.POST("/logout", middleware.AuthMiddleware(), userController.Logout)
	r.POST("/forgot-password", userController.ForgotPassword)
	r.POST("/reset-password", userController.ResetPassword)
}
