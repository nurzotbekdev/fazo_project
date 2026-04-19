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

type CouponController struct {
	CouponService services.CouponService
}

func NewCouponController(coupon services.CouponService) *CouponController {
	return &CouponController{CouponService: coupon}
}

func (coupon *CouponController) Create(ctx *gin.Context) {
	var body schemas.SchemasCoupon
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":  translate.T(ctx, "invalid_request"),
			"detail": err.Error(),
		})
		return
	}

	code := helper.GenerateCouponCode(8)

	newCoupon := models.Coupon{
		Code:        code,
		Type:        body.Type,
		Value:       body.Value,
		MinOrder:    body.MinOrder,
		MaxDiscount: body.MaxDiscount,
		UsageLimit:  body.UsageLimit,
		ExpiresAt:   body.ExpiresAt,
	}

	if err := coupon.CouponService.CreateCoupon(newCoupon); err != nil {
		if errors.Is(err, services.CouponCodeAlreadyExists) {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": translate.T(ctx, "coupon_code_already_exists"),
			})
			return
		}
		if errors.Is(err, services.InvalidCouponType) {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": translate.T(ctx, "invalid_coupon_type"),
			})
			return
		}
		if errors.Is(err, services.InvalidCouponValue) {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": translate.T(ctx, "invalid_coupon_value"),
			})
			return
		}
		if errors.Is(err, services.InvalidCouponExpireDate) {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": translate.T(ctx, "invalid_coupon_expire_date"),
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "server_short"),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "coupon_created"),
	})
}

func (coupon *CouponController) AdminGetCoupon(ctx *gin.Context) {
	coupons, err := coupon.CouponService.GetCouponAllAdmin()
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": translate.T(ctx, "coupon_not_found"),
		})
		return
	}

	response := make([]gin.H, 0)

	for _, row := range coupons {
		response = append(response, gin.H{
			"id":           row.ID,
			"code":         row.Code,
			"type":         row.Type,
			"value":        row.Value,
			"min_order":    row.MinOrder,
			"max_discount": row.MaxDiscount,
			"usage_limit":  row.UsageLimit,
			"used_count":   row.UsedCount,
			"expires_at":   row.ExpiresAt,
			"is_active":    row.IsActive,
			"created_at":   row.CreatedAt,
		})
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": response,
	})
}

func (coupon *CouponController) AdminDetail(ctx *gin.Context) {
	couponID, err := helper.ParseUintParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	row, err := coupon.CouponService.GetCouponByIDAdmin(couponID)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": translate.T(ctx, "coupon_not_found"),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"id":           row.ID,
		"code":         row.Code,
		"type":         row.Type,
		"value":        row.Value,
		"min_order":    row.MinOrder,
		"max_discount": row.MaxDiscount,
		"usage_limit":  row.UsageLimit,
		"used_count":   row.UsedCount,
		"expires_at":   row.ExpiresAt,
		"is_active":    row.IsActive,
		"created_at":   row.CreatedAt,
	})
}

func (coupon *CouponController) UpdateCoupon(ctx *gin.Context) {
	couponID, err := helper.ParseUintParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	var body schemas.UpdateCoupon
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":  translate.T(ctx, "invalid_request"),
			"detail": err.Error(),
		})
		return
	}

	if err := coupon.CouponService.SetCoupon(couponID, body); err != nil {
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": translate.T(ctx, "coupon_not_found"),
			})
		case errors.Is(err, services.CouponCodeAlreadyExists):
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": translate.T(ctx, "coupon_code_already_exists"),
			})
		case errors.Is(err, services.InvalidCouponType):
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": translate.T(ctx, "invalid_coupon_type"),
			})
		case errors.Is(err, services.InvalidCouponValue):
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": translate.T(ctx, "invalid_coupon_value"),
			})
		case errors.Is(err, services.InvalidCouponExpireDate):
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": translate.T(ctx, "invalid_coupon_expire_date"),
			})
		default:
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"error": translate.T(ctx, "server_short"),
			})
		}
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "coupon_update"),
	})
}

func (coupon *CouponController) UpdateCouponField(ctx *gin.Context) {
	couponID, err := helper.ParseUintParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	var fields map[string]interface{}
	if err := ctx.ShouldBindJSON(&fields); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, "invalid_request"),
		})
		return
	}

	allowed := map[string]bool{
		"type":         true,
		"value":        true,
		"min_order":    true,
		"max_discount": true,
		"usage_limit":  true,
		"expires_at":   true,
		"is_active":    true,
	}

	safeFields := make(map[string]interface{})
	for key, value := range fields {
		if allowed[key] {
			safeFields[key] = value
		}
	}

	if err := coupon.CouponService.SetCouponField(couponID, safeFields); err != nil {
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": translate.T(ctx, "coupon_not_found"),
			})
		case errors.Is(err, services.CouponCodeAlreadyExists):
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": translate.T(ctx, "coupon_code_already_exists"),
			})
		case errors.Is(err, services.InvalidCouponType):
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": translate.T(ctx, "invalid_coupon_type"),
			})
		case errors.Is(err, services.InvalidCouponValue):
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": translate.T(ctx, "invalid_coupon_value"),
			})
		case errors.Is(err, services.InvalidCouponExpireDate):
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": translate.T(ctx, "invalid_coupon_expire_date"),
			})
		default:
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"error": translate.T(ctx, "server_short"),
			})
		}
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "coupon_update"),
	})
}

func (coupon *CouponController) RemoveCoupon(ctx *gin.Context) {
	couponID, err := helper.ParseUintParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	if err := coupon.CouponService.DeleteCoupon(couponID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": translate.T(ctx, "coupon_not_found"),
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "server_short"),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "coupon_delete"),
	})
}

func (coupon *CouponController) AllCouponPublic(ctx *gin.Context) {
	coupons, err := coupon.CouponService.GetCouponPublic()
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": translate.T(ctx, "coupon_not_found"),
		})
		return
	}

	response := make([]gin.H, 0)

	for _, row := range coupons {
		response = append(response, gin.H{
			"id":           row.ID,
			"code":         row.Code,
			"type":         row.Type,
			"value":        row.Value,
			"min_order":    row.MinOrder,
			"max_discount": row.MaxDiscount,
			"usage_limit":  row.UsageLimit,
			"used_count":   row.UsedCount,
			"expires_at":   row.ExpiresAt,
			"created_at":   row.CreatedAt,
		})
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": response,
	})
}
