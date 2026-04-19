package models

import "gorm.io/gorm"

type ProductImage struct {
	gorm.Model
	ProductVariantID uint           `json:"product_variant_id" gorm:"index"`
	ProductVariant   ProductVariant `json:"product_variant" gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	Image            string         `json:"image" gorm:"size:255"`
	SortOrder        uint           `json:"sort_order" gorm:"default:0"`
}
