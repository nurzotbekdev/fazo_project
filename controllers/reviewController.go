package controllers

import (
	"errors"
	"fazo_api/helper"
	"fazo_api/models"
	"fazo_api/schemas"
	"fazo_api/services"
	"fazo_api/translate"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ReviewController struct {
	ReviewService services.ReviewService
}

func NewReviewController(review services.ReviewService) *ReviewController {
	return &ReviewController{ReviewService: review}
}

func (review *ReviewController) Create(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": translate.T(ctx, "user_not_fount"),
		})
		return
	}
	currentUser := user.(models.User)

	var body schemas.SchemasReview
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":  translate.T(ctx, "invalid_request"),
			"detail": err.Error(),
		})
		return
	}

	newReview := models.Review{
		UserID:    currentUser.ID,
		VariantID: body.VariantID,
		Title:     body.Title,
		Comment:   body.Comment,
		Rating:    body.Rating,
	}

	if err := review.ReviewService.CreateReview(newReview); err != nil {
		if errors.Is(err, services.ReviewAlreadyExists) {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": translate.T(ctx, "review_already_exists"),
			})
			return
		}

		if errors.Is(err, services.VariantNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": translate.T(ctx, "product_variant_not_found"),
			})
			return
		}

		if errors.Is(err, services.InvalidRating) {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": translate.T(ctx, "invalid_rating"),
			})
			return
		}

		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "server_short"),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "review_created"),
	})
}

func (review *ReviewController) AllReview(ctx *gin.Context) {
	reviews, err := review.ReviewService.GetAllReview()
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": translate.T(ctx, "review_not_found"),
		})
		return
	}

	response := make([]gin.H, 0)
	for _, row := range reviews {
		response = append(response, gin.H{
			"id":         row.ID,
			"variant_id": row.VariantID,
			"title":      row.Title,
			"comment":    row.Comment,
			"rating":     row.Rating,
			"first_name": row.User.Name,
		})
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": response,
	})
}

func (review *ReviewController) MyReview(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": translate.T(ctx, "user_not_fount"),
		})
		return

	}
	currentUser := user.(models.User)

	reviews, err := review.ReviewService.GetMyReview(currentUser.ID)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": translate.T(ctx, "review_not_found"),
		})
		return
	}

	response := make([]gin.H, 0)
	for _, row := range reviews {
		response = append(response, gin.H{
			"id":         row.ID,
			"variant_id": row.VariantID,
			"title":      row.Title,
			"comment":    row.Comment,
			"rating":     row.Rating,
			"first_name": row.User.Name,
		})
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": response,
	})
}

func (review *ReviewController) UpdatedReview(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": translate.T(ctx, "user_not_fount"),
		})
		return
	}

	currentUser := user.(models.User)

	reviewID, err := helper.ParseUintParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	var body schemas.UpdateReview
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, "invalid_request"),
		})
		return
	}

	if err := review.ReviewService.SetReview(reviewID, currentUser.ID, body); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": translate.T(ctx, "review_not_found"),
			})
			return
		}
		if errors.Is(err, services.VariantNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": translate.T(ctx, "product_variant_not_found"),
			})
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "server_short"),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "review_update"),
	})
}

func (review *ReviewController) RemoveReview(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": translate.T(ctx, "user_not_fount"),
		})
		return
	}

	currentUser := user.(models.User)

	reviewID, err := helper.ParseUintParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	if err := review.ReviewService.DeleteReview(reviewID, currentUser.ID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": translate.T(ctx, "review_not_found"),
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "server_short"),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "review_delete"),
	})
}

func (review *ReviewController) UpdateApproved(ctx *gin.Context) {
	reviewID, err := helper.ParseUintParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	var body schemas.UpdateIsApproved
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":  translate.T(ctx, "invalid_request"),
			"detail": err.Error(),
		})
		return
	}

	if err := review.ReviewService.SetReviewApproved(reviewID, body.IsApproved); err != nil {
		if errors.Is(err, services.ReviewNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": translate.T(ctx, "review_not_found"),
			})
			return
		}

		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "server_short"),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "review_update_approved"),
	})
}

func (review *ReviewController) AdminGetReviews(ctx *gin.Context) {
	reviews, err := review.ReviewService.GetReviewAllAdmin()
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": translate.T(ctx, "review_not_found"),
		})
		return
	}

	response := make([]gin.H, 0)

	for _, row := range reviews {
		response = append(response, gin.H{
			"id":          row.ID,
			"variant_id":  row.VariantID,
			"title":       row.Title,
			"comment":     row.Comment,
			"rating":      row.Rating,
			"is_approved": row.IsApproved,
		})
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": response,
	})
}
