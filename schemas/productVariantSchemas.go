package schemas

import "gorm.io/datatypes"

type SchemasProductVariant struct {
	ProductID uint           `json:"product_id" binding:"required"`
	Price     float64        `json:"price" binding:"required"`
	Discount  float64        `json:"discount"`
	Quantity  uint           `json:"quantity"`
	Options   datatypes.JSON `json:"options" binding:"required"`
}
