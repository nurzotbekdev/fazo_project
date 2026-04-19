package main

import (
	"fazo_api/config"
	"fazo_api/routes"

	"github.com/gin-gonic/gin"
)

func init() {
	config.LoadEnv()
	config.ConnectingDatabase()
	config.MigrateConfig()
	config.ConnectingRedis()
	config.ConnectingRabbitMQ()
}

func main() {
	router := gin.Default()
	routes.UserRoutes(router)
	routes.UserAddressRoutes(router)
	routes.BrandRoutes(router)
	routes.CategoryRoutes(router)
	routes.ProductRoutes(router)
	routes.ProductVariantRoutes(router)
	routes.ProductImageRoutes(router)
	routes.CartRoutes(router)
	routes.WishlistRoutes(router)
	routes.OrderRoutes(router)
	routes.ReviewRoutes(router)
	routes.PaymentRoutes(router)
	routes.CouponRoutes(router)
	routes.CouponUsageRoutes(router)
	routes.BannerRoutes(router)
	router.Run()
}
