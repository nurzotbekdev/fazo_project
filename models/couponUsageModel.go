package models

import "gorm.io/gorm"

type CouponUsage struct {
	gorm.Model
	UserID         uint    `json:"user_id" gorm:"index"`
	User           User    `json:"user" gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	OrderID        uint    `json:"order_id" gorm:"index"`
	Order          Order   `json:"order" gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	CouponID       uint    `json:"coupon_id"`
	Coupon         Coupon  `json:"coupon" gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	CouponCode     string  `json:"coupon_code" gorm:"index"`
	DiscountAmount float64 `json:"discount_amount" gorm:"type:decimal(10,2)"`
	FinalAmount    float64 `json:"final_amount" gorm:"type:decimal(10,2)"`
}
