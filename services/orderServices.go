package services

import (
	"errors"
	"fazo_api/config"
	"fazo_api/models"

	"gorm.io/gorm"
)

type OrderService interface {
	CreateOrder(order models.Order, orderItem []models.OrderItem) error
	GetAllOrder(userID uint) ([]models.Order, error)
	SetOrderStatus(orderID uint, status string) error
	SetOrderItemQuantity(orderItemID, userID, quantity uint) error
	DeleteOrderItem(userID, orderItemID uint) error
}

type orderService struct{}

func NewOrderService() OrderService {
	return &orderService{}
}

var (
	ProductVariantNotFounds = errors.New("product_variant_not_found")
	UserAdressNotFound      = errors.New("user_address_not_found")

	OrderNotFound      = errors.New("order_not_found")
	InvalidOrderStatus = errors.New("invalid_order_status")
	OrderStatusLocked  = errors.New("order_status_locked")
)

func (s *orderService) CreateOrder(order models.Order, orderItem []models.OrderItem) error {
	return config.DB.Transaction(func(tx *gorm.DB) error {
		for _, item := range orderItem {
			var variant models.ProductVariant
			if err := tx.First(&variant, item.VariantID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return ProductVariantNotFounds
				}
				return err
			}
		}

		var address models.UserAdress
		if err := tx.Where("id = ? AND user_id = ?", order.AddressID, order.UserID).First(&address).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return UserAdressNotFound
			}
			return err
		}

		if err := tx.Create(&order).Error; err != nil {
			return err
		}

		for i := range orderItem {
			orderItem[i].OrderID = order.ID
			if err := tx.Create(&orderItem[i]).Error; err != nil {
				return err
			}

			if err := tx.Model(&models.ProductVariant{}).
				Where("id = ?", orderItem[i].VariantID).
				UpdateColumn("order_count", gorm.Expr("order_count + ?", 1)).
				Error; err != nil {
				return err
			}
		}

		return nil
	})
}

func (s *orderService) GetAllOrder(userID uint) ([]models.Order, error) {
	var orders []models.Order

	err := config.DB.
		Where("user_id = ?", userID).
		Preload("Items.Variant.Product").
		Preload("Items.Variant.Images").
		Preload("Address").
		Find(&orders).Error

	if err != nil {
		return nil, err
	}

	return orders, nil
}

func (s *orderService) SetOrderStatus(orderID uint, status string) error {
	var order models.Order

	if err := config.DB.First(&order, orderID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return OrderNotFound
		}
		return err
	}

	if order.Status == "completed" {
		return OrderStatusLocked
	}

	allowed := map[string]bool{
		"pending":    true,
		"processing": true,
		"completed":  true,
	}

	if !allowed[status] {
		return InvalidOrderStatus
	}

	if order.Status == "pending" && status == "completed" {
		return InvalidOrderStatus
	}

	if err := config.DB.Model(&order).Update("status", status).Error; err != nil {
		return err
	}

	return nil
}

func (s *orderService) SetOrderItemQuantity(orderItemID, userID, quantity uint) error {
	var item models.OrderItem
	if err := config.DB.Preload("Order").Preload("Variant").
		First(&item, orderItemID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("order_item_not_found")
		}
		return err
	}

	if item.Order.UserID != userID {
		return errors.New("unauthorized")
	}
	if item.Order.Status != "pending" {
		return errors.New("cannot_edit_completed_order")
	}

	item.Quantity = quantity
	item.TotalPrice = float64(quantity) * item.Variant.ComparePrice
	if err := config.DB.Save(&item).Error; err != nil {
		return err
	}

	var total float64
	if err := config.DB.Model(&models.OrderItem{}).
		Where("order_id = ?", item.OrderID).
		Select("SUM(total_price)").
		Row().Scan(&total); err != nil {
		return err
	}

	if err := config.DB.Model(&models.Order{}).
		Where("id = ?", item.OrderID).
		Update("total_price", total).Error; err != nil {
		return err
	}

	return nil
}

func (s *orderService) DeleteOrderItem(userID, orderItemID uint) error {
	return config.DB.Transaction(func(tx *gorm.DB) error {
		var item models.OrderItem
		if err := tx.
			Joins("JOIN orders ON orders.id = order_items.order_id").
			Where("order_items.id = ? AND orders.user_id = ?", orderItemID, userID).
			First(&item).Error; err != nil {
			return err
		}

		if err := tx.Unscoped().Delete(&item).Error; err != nil {
			return err
		}

		if err := tx.
			Model(&models.ProductVariant{}).
			Where("id = ?", item.VariantID).
			UpdateColumn("order_count", gorm.Expr("GREATEST(order_count - 1, 0)")).
			Error; err != nil {
			return err
		}

		var order models.Order
		if err := tx.Preload("Items").First(&order, item.OrderID).Error; err != nil {
			return err
		}

		if len(order.Items) == 0 {
			return tx.Unscoped().Delete(&order).Error
		}

		var total float64
		for _, i := range order.Items {
			total += i.TotalPrice
		}
		order.TotalPrice = total

		return tx.Save(&order).Error
	})
}
