package schemas

type SchemasReview struct {
	VariantID uint    `json:"variant_id"`
	Title     string  `json:"title"`
	Comment   string  `json:"comment"`
	Rating    float32 `json:"rating"`
}

type UpdateReview struct {
	VariantID uint    `json:"variant_id" binding:"required"`
	Title     string  `json:"title" binding:"required"`
	Comment   string  `json:"comment" binding:"required"`
	Rating    float32 `json:"rating" binding:"required"`
}

type UpdateIsApproved struct {
	IsApproved bool `json:"is_approved" binding:"required"`
}
