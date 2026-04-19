package services

import (
	"errors"
	"fazo_api/config"
	"fazo_api/models"
	"time"

	"gorm.io/gorm"
)

type CouponUsageService interface {
	CreateCouponUsage(couponUsage models.CouponUsage) error
}

type couponUsageService struct{}

func NewCouponUsageService() CouponUsageService {
	return &couponUsageService{}
}

var (
	CouponNotFound          = errors.New("coupon_not_found")
	CouponAleardyUsage      = errors.New("coupon_alredy_usage")
	OrderAmountTooLow       = errors.New("order_amount_too_low")
	CouponUsageLimitReached = errors.New("coupon_usage_limit_reached")
	CouponExpired           = errors.New("coupon_expired")
	OrderNotBelongUser      = errors.New("order_not_belong_user")
)

func (s *couponUsageService) CreateCouponUsage(couponUsage models.CouponUsage) error {
	tx := config.DB.Begin()

	var order models.Order
	if err := tx.First(&order, couponUsage.OrderID).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return OrderNotFound
		}
		return err
	}

	var coupon models.Coupon
	if err := tx.
		Where("code = ? AND is_active = ?", couponUsage.CouponCode, true).
		First(&coupon).Error; err != nil {

		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return CouponNotFound
		}
		return err
	}

	if err := tx.
		Where("id = ? AND user_id = ?", couponUsage.OrderID, couponUsage.UserID).
		First(&order).Error; err != nil {

		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return OrderNotBelongUser
		}
		return err
	}

	if order.TotalPrice < coupon.MinOrder {
		tx.Rollback()
		return OrderAmountTooLow
	}

	if coupon.ExpiresAt != nil && time.Now().After(*coupon.ExpiresAt) {
		tx.Rollback()
		return CouponExpired
	}

	if coupon.UsageLimit > 0 && coupon.UsedCount >= coupon.UsageLimit {
		tx.Rollback()
		return CouponUsageLimitReached
	}

	var exist models.CouponUsage
	if err := tx.
		Where("order_id = ?", couponUsage.OrderID).
		First(&exist).Error; err == nil {

		tx.Rollback()
		return CouponAleardyUsage
	}

	var discount float64
	if coupon.Type == "percent" {
		discount = order.TotalPrice * coupon.Value / 100
		if coupon.MaxDiscount > 0 && discount > coupon.MaxDiscount {
			discount = coupon.MaxDiscount
		}
	} else {
		discount = coupon.Value
	}

	finalAmount := order.TotalPrice - discount
	if finalAmount < 0 {
		finalAmount = 0
	}

	if err := tx.Model(&models.Coupon{}).
		Where("id = ?", coupon.ID).
		UpdateColumn("used_count", gorm.Expr("used_count + 1")).Error; err != nil {

		tx.Rollback()
		return err
	}

	if err := tx.Model(&models.Payment{}).
		Where("order_id = ?", couponUsage.OrderID).
		UpdateColumn("amount", finalAmount).Error; err != nil {

		tx.Rollback()
		return err
	}

	couponUsage.CouponID = coupon.ID
	couponUsage.DiscountAmount = discount
	couponUsage.FinalAmount = finalAmount

	if err := tx.Create(&couponUsage).Error; err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}
