package models

import "gorm.io/gorm"

type OrderItem struct {
	gorm.Model
	OrderID    uint           `json:"order_id"`
	Order      Order          `json:"order" gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	VariantID  uint           `json:"variant_id"`
	Variant    ProductVariant `json:"product_variant" gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	Quantity   uint           `json:"quantity"`
	TotalPrice float64        `json:"total_price" gorm:"type:decimal(10,2)"`
}
