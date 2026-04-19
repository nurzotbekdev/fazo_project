package models

import (
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type ProductVariant struct {
	gorm.Model
	ProductID     uint           `json:"product_id" gorm:"index"`
	Product       Product        `json:"product" gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	Price         float64        `json:"price" gorm:"type:decimal(10,2)"`
	Discount      float64        `json:"discount" gorm:"type:decimal(5,2)"`
	ComparePrice  float64        `json:"compare_price" gorm:"type:decimal(10,2)"`
	Quantity      uint           `json:"quantity" gorm:"default:0"`
	CartCount     uint           `json:"cart_count" gorm:"default:0"`
	WishlistCount uint           `json:"wishlist_count" gorm:"default:0"`
	OrderCount    uint           `json:"order_count" gorm:"default:0"`
	Options       datatypes.JSON `json:"options" gorm:"type:json"`

	Images []ProductImage `json:"images" gorm:"foreignKey:ProductVariantID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}
