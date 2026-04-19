package schemas

type SchemasProduct struct {
	BrandID       uint   `json:"brand_id" binding:"required"`
	CategoryID    uint   `json:"category_id" binding:"required"`
	NameEn        string `json:"name_en" binding:"required"`
	NameUz        string `json:"name_uz" binding:"required"`
	DescriptionEn string `json:"description_en"`
	DescriptionUz string `json:"description_uz"`
}
