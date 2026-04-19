package controllers

import (
	"errors"
	"fazo_api/config"
	"fazo_api/helper"
	"fazo_api/models"
	"fazo_api/schemas"
	"fazo_api/services"
	"fazo_api/translate"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type OrderController struct {
	OrderService services.OrderService
}

func NewOrderController(order services.OrderService) *OrderController {
	return &OrderController{OrderService: order}
}

func (order *OrderController) Create(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": translate.T(ctx, "user_not_fount"),
		})
		return
	}
	currentUser := user.(models.User)

	var body schemas.SchemasOrder
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, "invalid_request"),
		})
		return
	}

	var orderItems []models.OrderItem
	var orderTotal float64 = 0

	for _, item := range body.Items {
		var variant models.ProductVariant
		if err := config.DB.First(&variant, item.VariantID).Error; err != nil {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": translate.T(ctx, "product_variant_not_found"),
			})
			return
		}

		itemTotal := float64(item.Quantity) * variant.ComparePrice
		orderItem := models.OrderItem{
			VariantID:  variant.ID,
			Quantity:   item.Quantity,
			TotalPrice: itemTotal,
		}
		orderItems = append(orderItems, orderItem)
		orderTotal += itemTotal
	}

	var address models.UserAdress
	if err := config.DB.Where("id = ? AND user_id = ?", body.AddressID, currentUser.ID).First(&address).Error; err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": translate.T(ctx, "user_address_not_found"),
		})
		return
	}

	newOrder := models.Order{
		UserID:     currentUser.ID,
		AddressID:  body.AddressID,
		TotalPrice: orderTotal,
		Status:     "pending",
	}

	if err := order.OrderService.CreateOrder(newOrder, orderItems); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error":  translate.T(ctx, "server_short"),
			"detail": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "created_order"),
	})
}

func (order *OrderController) AllOrder(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": translate.T(ctx, "user_not_fount"),
		})
		return
	}
	currentUser := user.(models.User)

	orders, err := order.OrderService.GetAllOrder(currentUser.ID)
	if err != nil || len(orders) == 0 {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": translate.T(ctx, "order_not_found"),
		})
		return
	}

	lang := ctx.DefaultQuery("lang", "en")
	response := make([]gin.H, 0)

	for _, c := range orders {
		items := make([]gin.H, 0)
		for _, item := range c.Items {
			var productName string
			if lang == "uz" {
				productName = item.Variant.Product.NameUz
			} else {
				productName = item.Variant.Product.NameEn
			}

			var mainImage string
			for _, img := range item.Variant.Images {
				if img.SortOrder == 1 {
					mainImage = img.Image
					break
				}
			}

			items = append(items, gin.H{
				"id":          item.ID,
				"variant_id":  item.VariantID,
				"quantity":    item.Quantity,
				"total_price": item.TotalPrice,
				"variant": gin.H{
					"price":         item.Variant.Price,
					"compare_price": item.Variant.ComparePrice,
					"discount":      item.Variant.Discount,
					"image":         mainImage,
					"product": gin.H{
						"id":   item.Variant.Product.ID,
						"name": productName,
					},
				},
			})
		}

		response = append(response, gin.H{
			"id":          c.ID,
			"user_id":     c.UserID,
			"total_price": c.TotalPrice,
			"status":      c.Status,
			"items":       items,
			"address": gin.H{
				"id":             c.Address.ID,
				"phone_number":   c.Address.PhoneNumber,
				"region":         c.Address.Region,
				"city":           c.Address.City,
				"street_address": c.Address.StreetAddress,
			},
			"created_at": c.CreatedAt,
		})
	}

	ctx.JSON(http.StatusOK, response)
}

func (order *OrderController) UpdateOrderStatus(ctx *gin.Context) {
	orderID, err := helper.ParseUintParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	var body schemas.SchemasStatus
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, "invalid_request"),
		})
		return
	}

	if err := order.OrderService.SetOrderStatus(orderID, body.Status); err != nil {
		switch err {
		case services.OrderNotFound:
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": translate.T(ctx, "order_not_found"),
			})
		case services.InvalidOrderStatus:
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": translate.T(ctx, "invalid_order_status"),
			})
		case services.OrderStatusLocked:
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": translate.T(ctx, "order_status_locked"),
			})
		default:
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"error": translate.T(ctx, "server_short"),
			})
		}
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "order_status_updated"),
	})
}

func (order *OrderController) UpdateOrderItem(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": translate.T(ctx, "user_not_fount"),
		})
		return
	}
	currentUser := user.(models.User)

	orderItemID, err := helper.ParseUintParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	var body schemas.SchemasQuantity
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, "invalid_request"),
		})
		return
	}

	if err := order.OrderService.SetOrderItemQuantity(orderItemID, currentUser.ID, body.Quantity); err != nil {
		switch err.Error() {
		case "order_item_not_found":
			ctx.JSON(http.StatusNotFound, gin.H{"error": translate.T(ctx, "order_item_not_found")})
		case "unauthorized":
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": translate.T(ctx, "unauthorized")})
		case "cannot_edit_completed_order":
			ctx.JSON(http.StatusBadRequest, gin.H{"error": translate.T(ctx, "cannot_edit_completed_order")})
		default:
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": translate.T(ctx, "server_short")})
		}
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": translate.T(ctx, "order_item_updated")})
}

func (order *OrderController) RemoveOrderItem(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": translate.T(ctx, "user_not_fount"),
		})
		return
	}
	currentUser := user.(models.User)

	orderItemID, err := helper.ParseUintParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	if err := order.OrderService.DeleteOrderItem(currentUser.ID, orderItemID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": translate.T(ctx, "order_not_found"),
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "server_short"),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "order_delete"),
	})
}
