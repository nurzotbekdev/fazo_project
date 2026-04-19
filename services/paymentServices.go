package services

import (
	"errors"
	"fazo_api/config"
	"fazo_api/models"

	"gorm.io/gorm"
)

type PaymentService interface {
	CreatePayment(payment models.Payment) error
	GetAllPaymet(userID uint) ([]models.Payment, error)
	GetPaymetByID(ID uint) (models.Payment, error)
	SetPaymentStatus(ID uint, status string) error
}

type paymentService struct{}

func NewPaymentService() PaymentService {
	return &paymentService{}
}

var (
	PaymentAlreadyDone = errors.New("payment_already_done")
	PaymentNotFound    = errors.New("payment_not_found")

	InvalidPaymentStatus = errors.New("invalid_payment_status")
)

func (s *paymentService) CreatePayment(payment models.Payment) error {
	return config.DB.Transaction(func(tx *gorm.DB) error {
		var order models.Order
		if err := tx.Where("id = ? AND user_id = ?", payment.OrderID, payment.UserID).First(&order).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return OrderNotFound
			}
			return err
		}

		var existingPayment models.Payment
		if err := tx.Where("order_id = ?", order.ID).First(&existingPayment).Error; err == nil {
			return PaymentAlreadyDone
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		payment.Amount = order.TotalPrice
		if err := tx.Create(&payment).Error; err != nil {
			return err
		}

		if err := tx.Model(&order).Update("status", "paid").Error; err != nil {
			return err
		}

		return nil
	})
}

func (s *paymentService) GetAllPaymet(userID uint) ([]models.Payment, error) {
	var payment []models.Payment
	err := config.DB.Where("user_id = ?", userID).Find(&payment).Error
	return payment, err
}

func (s *paymentService) GetPaymetByID(ID uint) (models.Payment, error) {
	var payment models.Payment
	err := config.DB.Where("id = ?", ID).First(&payment).Error
	return payment, err
}

func (s *paymentService) SetPaymentStatus(ID uint, status string) error {
	var payment models.Payment

	if err := config.DB.First(&payment, ID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return PaymentNotFound
		}
		return err
	}

	allowed := map[string]bool{
		"pending": true,
		"failed":  true,
		"paid":    true,
	}

	if !allowed[status] {
		return InvalidPaymentStatus
	}

	payment.Status = status
	if err := config.DB.Save(&payment).Error; err != nil {
		return err
	}

	return nil
}
