package models

import "gorm.io/gorm"

type Wishlist struct {
	gorm.Model
	UserID uint           `json:"user_id"`
	User   User           `json:"user" gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	Items  []WishlistItem `json:"items" gorm:"foreignKey:WishlistID"`
}
