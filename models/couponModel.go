package models

import (
	"time"

	"gorm.io/gorm"
)

type Coupon struct {
	gorm.Model
	Code        string     `json:"code" gorm:"size:50;uniqueIndex;not null"`
	Type        string     `json:"type" gorm:"size:20;not null"`
	Value       float64    `json:"value" gorm:"type:decimal(10,2);not null"`
	MinOrder    float64    `json:"min_order" gorm:"type:decimal(10,2);default:0"`
	MaxDiscount float64    `json:"max_discount" gorm:"type:decimal(10,2)"`
	UsageLimit  uint       `json:"usage_limit"`
	UsedCount   uint       `json:"used_count" gorm:"default:0"`
	ExpiresAt   *time.Time `json:"expires_at" gorm:"type:timestamptz"`
	IsActive    bool       `json:"is_active" gorm:"default:true"`
}
