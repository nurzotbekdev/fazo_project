package schemas

type SchemasAddress struct {
	PhoneNumber   string `json:"phone_number" binding:"required"`
	Region        string `json:"region" binding:"required"`
	City          string `json:"city" binding:"required"`
	StreetAddress string `json:"street_address" binding:"required"`
}
