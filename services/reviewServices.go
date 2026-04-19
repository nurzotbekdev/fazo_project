package services

import (
	"errors"
	"fazo_api/config"
	"fazo_api/models"
	"fazo_api/schemas"

	"gorm.io/gorm"
)

type ReviewService interface {
	CreateReview(review models.Review) error
	GetAllReview() ([]models.Review, error)
	GetMyReview(userID uint) ([]models.Review, error)
	SetReview(ID, userID uint, data schemas.UpdateReview) error
	DeleteReview(ID, userID uint) error
	SetReviewApproved(ID uint, is_approved bool) error
	GetReviewAllAdmin() ([]models.Review, error)
}

type reviewService struct{}

func NewReviewService() ReviewService {
	return &reviewService{}
}

var (
	VariantNotFound     = errors.New("product_variant_not_found")
	InvalidRating       = errors.New("invalid_rating")
	ReviewNotFound      = errors.New("review_not_found")
	ReviewAlreadyExists = errors.New("review_already_exists")
)

func (s *reviewService) CreateReview(review models.Review) error {
	if review.Rating < 1 || review.Rating > 5 {
		return InvalidRating
	}

	var variant models.ProductVariant
	if err := config.DB.First(&variant, review.VariantID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return VariantNotFound
		}
		return err
	}

	var existingReview models.Review
	err := config.DB.
		Where("user_id = ? AND variant_id = ?", review.UserID, review.VariantID).
		First(&existingReview).Error

	if err == nil {
		return ReviewAlreadyExists
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	return config.DB.Create(&review).Error
}

func (s *reviewService) GetAllReview() ([]models.Review, error) {
	var reviews []models.Review
	if err := config.DB.
		Preload("User").
		Where("is_approved = ?", true).
		Find(&reviews).Error; err != nil {
		return nil, err
	}

	return reviews, nil
}

func (s *reviewService) GetMyReview(userID uint) ([]models.Review, error) {
	var reviews []models.Review
	if err := config.DB.
		Preload("User").
		Where("user_id = ? AND is_approved = ?", userID, true).
		Find(&reviews).Error; err != nil {
		return nil, err
	}

	return reviews, nil
}

func (s *reviewService) SetReview(ID, userID uint, data schemas.UpdateReview) error {
	if data.Rating < 1 || data.Rating > 5 {
		return InvalidRating
	}

	var variant models.ProductVariant
	if err := config.DB.First(&variant, data.VariantID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return VariantNotFound
		}
		return err
	}

	updates := map[string]interface{}{
		"variant_id": data.VariantID,
		"title":      data.Title,
		"comment":    data.Comment,
		"rating":     data.Rating,
	}

	result := config.DB.
		Model(&models.Review{}).
		Where("id = ? AND user_id= ? AND is_approved = ?", ID, userID, true).
		Updates(updates)

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (s *reviewService) DeleteReview(ID, userID uint) error {
	result := config.DB.Unscoped().Where("id = ? AND user_id = ?", ID, userID).Delete(&models.Review{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil

}

func (s *reviewService) SetReviewApproved(ID uint, isApproved bool) error {
	var review models.Review
	if err := config.DB.First(&review, ID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ReviewNotFound
		}
		return err
	}

	if err := config.DB.Model(&review).
		Update("is_approved", isApproved).Error; err != nil {
		return err
	}

	return nil
}

func (s *reviewService) GetReviewAllAdmin() ([]models.Review, error) {
	var review []models.Review

	if err := config.DB.Order("created_at DESC").Find(&review).Error; err != nil {
		return nil, err
	}

	return review, nil
}
