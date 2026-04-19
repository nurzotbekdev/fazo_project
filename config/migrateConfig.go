package config

import "fazo_api/models"

func MigrateConfig() {
	DB.AutoMigrate(
		&models.User{},
		&models.UserAdress{},
		&models.Brand{},
		&models.Category{},
		&models.Product{},
		&models.ProductVariant{},
		&models.ProductImage{},
		&models.Card{},
		&models.CardItem{},
		&models.Wishlist{},
		&models.WishlistItem{},
		&models.Order{},
		&models.OrderItem{},
		&models.Review{},
		&models.Payment{},
		&models.Coupon{},
		&models.CouponUsage{},
		&models.Banner{},
	)
}
