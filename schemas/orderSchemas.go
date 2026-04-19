package schemas

type SchemasOrderItem struct {
	VariantID uint `json:"variant_id"`
	Quantity  uint `json:"quantity"`
}

type SchemasOrder struct {
	AddressID uint               `json:"address_id"`
	Items     []SchemasOrderItem `json:"items"`
}

type SchemasStatus struct {
	Status string `json:"status"`
}
