package schemas

type SchemasPayment struct {
	OrderID uint   `json:"order_id"`
	Method  string `json:"method"`
}
