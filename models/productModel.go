package models

import "gorm.io/gorm"

type Product struct {
	gorm.Model
	BrandID       uint     `json:"brand_id" gorm:"index"`
	Brand         Brand    `json:"brand" gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	CategoryID    uint     `json:"category_id" gorm:"index"`
	Category      Category `json:"category" gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	NameEn        string   `json:"name_en" gorm:"size:150;not null"`
	NameUz        string   `json:"name_uz" gorm:"size:150;not null"`
	DescriptionEn string   `json:"description_en" gorm:"type:text"`
	DescriptionUz string   `json:"description_uz" gorm:"type:text"`
}
