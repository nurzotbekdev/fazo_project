package schemas

type SchemasWishlistItem struct {
	VariantID uint `json:"variant_id"`
}

type SchemasWishlist struct {
	Items []SchemasWishlistItem `json:"items"`
}
