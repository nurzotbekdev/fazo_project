package services

import (
	"errors"
	"fazo_api/config"
	"fazo_api/models"
	"fazo_api/schemas"
	"time"

	"gorm.io/gorm"
)

type CouponService interface {
	CreateCoupon(coupon models.Coupon) error
	GetCouponAllAdmin() ([]models.Coupon, error)
	GetCouponByIDAdmin(ID uint) (models.Coupon, error)
	SetCoupon(ID uint, data schemas.UpdateCoupon) error
	SetCouponField(ID uint, fields map[string]interface{}) error
	DeleteCoupon(ID uint) error
	GetCouponPublic() ([]models.Coupon, error)
}

type couponService struct{}

func NewCouponService() CouponService {
	return &couponService{}
}

var (
	CouponCodeAlreadyExists = errors.New("coupon_code_already_exists")
	InvalidCouponType       = errors.New("invalid_coupon_type")
	InvalidCouponValue      = errors.New("invalid_coupon_value")
	InvalidCouponExpireDate = errors.New("invalid_coupon_expire_date")
)

func (s *couponService) CreateCoupon(coupon models.Coupon) error {
	var count int64
	config.DB.Model(&models.Coupon{}).
		Where("code = ?", coupon.Code).
		Count(&count)

	if count > 0 {
		return CouponCodeAlreadyExists
	}

	if coupon.Type != "percent" && coupon.Type != "fixed" {
		return InvalidCouponType
	}

	if coupon.Value <= 0 {
		return InvalidCouponValue
	}

	if coupon.Type == "percent" && coupon.Value > 100 {
		return InvalidCouponValue
	}

	if coupon.ExpiresAt != nil && coupon.ExpiresAt.Before(time.Now()) {
		return InvalidCouponExpireDate
	}

	return config.DB.Create(&coupon).Error
}

func (s *couponService) GetCouponAllAdmin() ([]models.Coupon, error) {
	var coupon []models.Coupon
	err := config.DB.Order("created_at DESC").Find(&coupon).Error
	return coupon, err
}

func (s *couponService) GetCouponByIDAdmin(ID uint) (models.Coupon, error) {
	var coupon models.Coupon
	err := config.DB.Where("id = ?", ID).First(&coupon).Error
	return coupon, err
}

func (s *couponService) SetCoupon(ID uint, data schemas.UpdateCoupon) error {
	var coupon models.Coupon

	if err := config.DB.First(&coupon, ID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return gorm.ErrRecordNotFound
		}
		return err
	}

	switch {
	case data.Type != "percent" && data.Type != "fixed":
		return InvalidCouponType
	case data.Value <= 0:
		return InvalidCouponValue
	case data.Type == "percent" && data.Value > 100:
		return InvalidCouponValue
	case data.ExpiresAt != nil && data.ExpiresAt.Before(time.Now()):
		return InvalidCouponExpireDate
	}

	updates := map[string]interface{}{
		"type":         data.Type,
		"value":        data.Value,
		"min_order":    data.MinOrder,
		"max_discount": data.MaxDiscount,
		"usage_limit":  data.UsageLimit,
		"expires_at":   data.ExpiresAt,
		"is_active":    data.IsActive,
	}

	result := config.DB.Model(&models.Coupon{}).Where("id = ?", ID).Updates(updates)
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (s *couponService) SetCouponField(ID uint, fields map[string]interface{}) error {
	for key, value := range fields {
		switch key {

		case "type":
			v, ok := value.(string)
			if !ok || (v != "percent" && v != "fixed") {
				return InvalidCouponType
			}

		case "value":
			v, ok := value.(float64)
			if !ok || v <= 0 {
				return InvalidCouponValue
			}

			if t, ok := fields["type"].(string); ok && t == "percent" && v > 100 {
				return InvalidCouponValue
			}

		case "expires_at":
			v, ok := value.(time.Time)
			if ok && v.Before(time.Now()) {
				return InvalidCouponExpireDate
			}

		case "min_order", "max_discount":
			v, ok := value.(float64)
			if !ok || v < 0 {
				return InvalidCouponValue
			}

		case "usage_limit":
			v, ok := value.(float64)
			if !ok || v < 0 {
				return InvalidCouponValue
			}

		case "is_active":
			_, ok := value.(bool)
			if !ok {
				return errors.New("invalid_is_active")
			}
		}
	}

	result := config.DB.
		Model(&models.Coupon{}).
		Where("id = ?", ID).
		Updates(fields)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (s *couponService) DeleteCoupon(ID uint) error {
	result := config.DB.Unscoped().Where("id = ?", ID).Delete(&models.Coupon{})
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (s *couponService) GetCouponPublic() ([]models.Coupon, error) {
	var coupon []models.Coupon
	err := config.DB.Order("created_at DESC").Where("is_active = ?", true).Find(&coupon).Error
	return coupon, err
}
