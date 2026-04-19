package controllers

import (
	"errors"
	"fazo_api/models"
	"fazo_api/schemas"
	"fazo_api/services"
	"fazo_api/translate"
	"net/http"

	"github.com/gin-gonic/gin"
)

type CouponUsageController struct {
	CouponUsageService services.CouponUsageService
}

func NewCouponUsageController(couponUsage services.CouponUsageService) *CouponUsageController {
	return &CouponUsageController{CouponUsageService: couponUsage}
}

func (couponUsage *CouponUsageController) Create(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": translate.T(ctx, "user_not_fount"),
		})
		return
	}
	currentUser := user.(models.User)

	var body schemas.SchemasCouponUsage
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":  translate.T(ctx, "invalid_request"),
			"detail": err.Error(),
		})
		return
	}

	newCouponUsage := models.CouponUsage{
		UserID:     currentUser.ID,
		OrderID:    body.OrderID,
		CouponCode: body.CouponCode,
	}

	if err := couponUsage.CouponUsageService.CreateCouponUsage(newCouponUsage); err != nil {
		switch {
		case errors.Is(err, services.OrderNotFound):
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": translate.T(ctx, "order_not_found"),
			})

		case errors.Is(err, services.CouponNotFound):
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": translate.T(ctx, "coupon_not_found"),
			})

		case errors.Is(err, services.OrderNotBelongUser):
			ctx.JSON(http.StatusForbidden, gin.H{
				"error": translate.T(ctx, "order_not_belong_user"),
			})

		case errors.Is(err, services.CouponAleardyUsage):
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": translate.T(ctx, "coupon_alredy_usage"),
			})

		case errors.Is(err, services.OrderAmountTooLow):
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": translate.T(ctx, "order_amount_too_low"),
			})

		case errors.Is(err, services.CouponUsageLimitReached):
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": translate.T(ctx, "coupon_usage_limit_reached"),
			})

		case errors.Is(err, services.CouponExpired):
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": translate.T(ctx, "coupon_expired"),
			})

		default:
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"error": translate.T(ctx, "server_short"),
			})
		}
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "coupon_usage_created"),
	})
}
