package services

import (
	"errors"
	"fazo_api/config"
	"fazo_api/helper"
	"fazo_api/models"
	"fazo_api/schemas"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type UserService interface {
	CreateUser(user models.User) error
	SignInUser(email string, password string) (models.User, error)
	RefreshAccessToken(refreshToken string) (string, error)
	CreateAdmin(admin models.User) error
	PutProfile(userID uint, data schemas.UserUpdate) error
	PutProfileFiled(userID uint, fields map[string]interface{}) error
	EndSession(refreshToken string) error
	SendResetPasswordLink(email string) error
	ResetPassword(token, newPassword string) error
}

type userService struct{}

func NewUserServices() UserService {
	return &userService{}
}

func (s *userService) CreateUser(user models.User) error {
	hash, err := helper.HashPassword(user.Password)
	if err != nil {
		return err
	}
	user.Password = hash
	return config.DB.Create(&user).Error
}

func (s *userService) SignInUser(email string, password string) (models.User, error) {
	var user models.User

	if err := config.DB.Where("email = ?", email).First(&user).Error; err != nil {
		return user, errors.New("invalid_credentials")
	}

	if !helper.CheckPasswordHash(password, user.Password) {
		return user, errors.New("invalid_credentials")
	}

	return user, nil
}

func (s *userService) RefreshAccessToken(refreshToken string) (string, error) {
	return helper.RefreshAccessToken(refreshToken)
}

func (s *userService) CreateAdmin(admin models.User) error {
	rawPassword := helper.GenerateStrongPassword(8)

	subject := "Admin Account Created"
	body := fmt.Sprintf("<h1>Welcome!</h1><p>Your password: <b>%s</b></p>", rawPassword)

	if err := helper.SendEmail(admin.Email, subject, body); err != nil {
		return fmt.Errorf("email yuborilmadi: %w", err)
	}

	hashedPassword, err := helper.HashPassword(rawPassword)
	if err != nil {
		return fmt.Errorf("password hash xato: %w", err)
	}

	admin.Password = hashedPassword
	admin.Role = "admin"

	if err := config.DB.Create(&admin).Error; err != nil {
		return fmt.Errorf("admin DB ga yozilmadi: %w", err)
	}

	return nil
}

func (s *userService) PutProfile(userID uint, data schemas.UserUpdate) error {
	updates := map[string]interface{}{
		"name":    data.Name,
		"surname": data.Surname,
		"email":   data.Email,
	}

	if data.Password != "" {
		hash, err := helper.HashPassword(data.Password)
		if err != nil {
			return err
		}
		updates["password"] = hash
	}

	result := config.DB.Model(&models.User{}).
		Where("id = ?", userID).
		Updates(updates)

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (s *userService) PutProfileFiled(userID uint, fields map[string]interface{}) error {
	if passwordVal, ok := fields["password"]; ok {
		password, ok := passwordVal.(string)
		if !ok {
			return fmt.Errorf("password is not a string")
		}

		hash, err := helper.HashPassword(password)
		if err != nil {
			return err
		}

		fields["password"] = string(hash)
	}

	result := config.DB.Model(&models.User{}).
		Where("id = ?", userID).
		Updates(fields)

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return result.Error
}

func (s *userService) EndSession(refreshToken string) error {
	err := config.RedisClient.Del(config.Ctx, refreshToken).Err()
	if err != nil && err != redis.Nil {
		return err
	}

	return nil
}

func (s *userService) SendResetPasswordLink(email string) error {
	var user models.User
	if err := config.DB.Where("email = ?", email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return err
	}

	token := helper.GenerateSecureToken(32)

	err := config.RedisClient.Set(config.Ctx, "reset:"+token, user.ID, 15*time.Minute).Err()
	if err != nil {
		return err
	}

	resetLink := "https://your-site.com/reset-password?token=" + token

	return helper.SendEmail(
		user.Email,
		"Reset password",
		"Reset your password using this link:\n"+resetLink,
	)

}

func (s *userService) ResetPassword(token, newPassword string) error {
	userIDStr, err := config.RedisClient.Get(config.Ctx, "reset:"+token).Result()
	if err != nil {
		return errors.New("invalid_or_expired_token")
	}

	hashed, err := helper.HashPassword(newPassword)
	if err != nil {
		return err
	}

	result := config.DB.Model(&models.User{}).
		Where("id = ?", userIDStr).
		Update("password", hashed)

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	config.RedisClient.Del(config.Ctx, "reset:"+token)

	return nil
}
