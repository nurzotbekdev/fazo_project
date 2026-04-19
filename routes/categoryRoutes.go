package routes

import (
	"fazo_api/controllers"
	"fazo_api/middleware"
	"fazo_api/services"

	"github.com/gin-gonic/gin"
)

func CategoryRoutes(r *gin.Engine) {
	categoryService := services.NewCategoryService()

	categoryController := controllers.NewCategoryController(
		categoryService,
	)

	r.POST("/category", middleware.AuthMiddleware(), middleware.AdminOnly(), categoryController.Create)
	r.GET("/category", middleware.AuthMiddleware(), categoryController.AllCategory)
	r.GET("/category/:id", middleware.AuthMiddleware(), categoryController.Detail)
	r.PUT("/category/:id", middleware.AuthMiddleware(), middleware.AdminOnly(), categoryController.UpdatedCategory)
	r.PATCH("/category/:id", middleware.AuthMiddleware(), middleware.AdminOnly(), categoryController.UpdatedCategoryField)
	r.DELETE("/category/:id", middleware.AuthMiddleware(), middleware.AdminOnly(), categoryController.RemoveCategory)
}
