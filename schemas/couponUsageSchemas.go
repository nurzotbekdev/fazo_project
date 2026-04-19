package schemas

type SchemasCouponUsage struct {
	OrderID    uint   `json:"order_id"`
	CouponCode string `json:"coupon_code"`
}
