package schemas

import "time"

type SchemasCoupon struct {
	Type        string     `json:"type"`
	Value       float64    `json:"value"`
	MinOrder    float64    `json:"min_order"`
	MaxDiscount float64    `json:"max_discount"`
	UsageLimit  uint       `json:"usage_limit"`
	ExpiresAt   *time.Time `json:"expires_at" `
}

type UpdateCoupon struct {
	Type        string     `json:"type"`
	Value       float64    `json:"value"`
	MinOrder    float64    `json:"min_order"`
	MaxDiscount float64    `json:"max_discount"`
	UsageLimit  uint       `json:"usage_limit"`
	ExpiresAt   *time.Time `json:"expires_at"`
	IsActive    bool       `json:"is_active"`
}
