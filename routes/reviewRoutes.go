package routes

import (
	"fazo_api/controllers"
	"fazo_api/middleware"
	"fazo_api/services"

	"github.com/gin-gonic/gin"
)

func ReviewRoutes(r *gin.Engine) {
	reviewService := services.NewReviewService()

	reviewController := controllers.NewReviewController(reviewService)

	r.POST("/review", middleware.AuthMiddleware(), reviewController.Create)
	r.GET("/review", middleware.AuthMiddleware(), reviewController.AllReview)
	r.GET("/review/me", middleware.AuthMiddleware(), reviewController.MyReview)
	r.PUT("/review/:id", middleware.AuthMiddleware(), reviewController.UpdatedReview)
	r.DELETE("/review/:id", middleware.AuthMiddleware(), reviewController.RemoveReview)
	r.PATCH("/review/:id", middleware.AuthMiddleware(), middleware.AdminOnly(), reviewController.UpdateApproved)
	r.GET("/admin/reviews", middleware.AuthMiddleware(), middleware.AdminOnly(), reviewController.AdminGetReviews)
}
