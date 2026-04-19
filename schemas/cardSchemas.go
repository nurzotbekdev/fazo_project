package schemas

type SchemasCartItem struct {
	VariantID uint `json:"variant_id"`
	Quantity  uint `json:"quantity"`
}

type SchemasCart struct {
	Items []SchemasCartItem `json:"items"`
}

type SchemasQuantity struct {
	Quantity uint `json:"quantity"`
}
