package models

import "gorm.io/gorm"

type CardItem struct {
	gorm.Model
	CartID     uint           `json:"card_id"`
	VariantID  uint           `json:"variant_id"`
	Variant    ProductVariant `json:"product_variant" gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	Quantity   uint           `json:"quantity"`
	TotalPrice float64        `json:"total_price" gorm:"type:decimal(10,2)"`
}
