package models

import "gorm.io/gorm"

type Review struct {
	gorm.Model
	UserID     uint           `json:"user_id" gorm:"index"`
	User       User           `json:"user" gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	VariantID  uint           `json:"variant_id" gorm:"index"`
	Variant    ProductVariant `json:"product_variant" gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	Title      string         `json:"title" gorm:"size:200"`
	Comment    string         `json:"comment" gorm:"type:text"`
	Rating     float32        `json:"rating"`
	IsApproved bool           `json:"is_approved" gorm:"default:false"`
}
