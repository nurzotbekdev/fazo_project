package models

import "gorm.io/gorm"

type WishlistItem struct {
	gorm.Model
	WishlistID uint           `json:"wishlist_id" gorm:"index:idx_wishlist_variant,unique"`
	VariantID  uint           `json:"variant_id" gorm:"index:idx_wishlist_variant,unique"`
	Variant    ProductVariant `json:"product_variant" gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}
