package helper

import (
	"errors"
	"fazo_api/config"
	"fazo_api/models"
	"regexp"
	"strings"
	"unicode"

	"gorm.io/gorm"
)

func isStrongPassword(password string) bool {
	hasUpper := false
	hasDigit := false

	for _, ch := range password {
		if unicode.IsUpper(ch) {
			hasUpper = true
		}
		if unicode.IsDigit(ch) {
			hasDigit = true
		}
	}

	return hasUpper && hasDigit
}

func ValidateUserRegister(name, surname, email, password string) error {
	if len(strings.TrimSpace(name)) < 3 {
		return errors.New("name_short")
	}

	if len(strings.TrimSpace(surname)) < 3 {
		return errors.New("surname_short")
	}

	if !strings.Contains(email, "@") {
		return errors.New("email_short")
	}

	if len(password) < 6 {
		return errors.New("password_short")
	}

	if !isStrongPassword(password) {
		return errors.New("password_validate")
	}

	var user models.User
	err := config.DB.Where("email = ?", email).First(&user).Error

	if err == nil {
		return errors.New("email_exists")
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return errors.New("database_error")
	}

	return nil
}

func ValidateUserLogin(email, password string) error {
	if !strings.Contains(email, "@") {
		return errors.New("email_short")
	}

	if len(password) < 6 {
		return errors.New("password_short")
	}

	if !isStrongPassword(password) {
		return errors.New("password_validate")
	}

	return nil
}

func ValidateAdminRegister(name, surname, email string) error {
	if len(strings.TrimSpace(name)) < 3 {
		return errors.New("name_short")
	}

	if len(strings.TrimSpace(surname)) < 3 {
		return errors.New("surname_short")
	}

	if !strings.Contains(email, "@") {
		return errors.New("email_short")
	}

	var user models.User
	err := config.DB.Where("email = ?", email).First(&user).Error

	if err == nil {
		return errors.New("email_exists")
	}

	return nil
}

func ValidateUserUpdate(name, surname, email, password string) error {
	if len(strings.TrimSpace(name)) < 3 {
		return errors.New("name_short")
	}

	if len(strings.TrimSpace(surname)) < 3 {
		return errors.New("surname_short")
	}

	if !strings.Contains(email, "@") {
		return errors.New("email_short")
	}

	if len(password) < 6 {
		return errors.New("password_short")
	}

	if !isStrongPassword(password) {
		return errors.New("password_validate")
	}

	return nil
}

func ValidateForgotPassword(email string) error {
	if !strings.Contains(email, "@") {
		return errors.New("email_short")
	}
	return nil
}

func ValidateResetPassword(password string) error {
	if len(password) < 6 {
		return errors.New("password_short")
	}

	if !isStrongPassword(password) {
		return errors.New("password_validate")
	}

	return nil
}

func ValidateAddress(phone_number, region, city, street_address string) error {
	phoneRegex := regexp.MustCompile(`^\+998[0-9]{9}$`)
	if !phoneRegex.MatchString(phone_number) {
		return errors.New("phone_number")
	}

	if len(region) < 2 {
		return errors.New("region_short")
	}

	if len(city) < 2 {
		return errors.New("city_short")
	}

	if len(street_address) < 5 {
		return errors.New("street_short")
	}

	return nil
}

func ValidateAddressFiled(fields map[string]interface{}) error {
	if phone, ok := fields["phone_number"].(string); ok {
		phoneRegex := regexp.MustCompile(`^\+998[0-9]{9}$`)
		if !phoneRegex.MatchString(phone) {
			return errors.New("phone_number")
		}
	}

	if region, ok := fields["region"].(string); ok {
		if len(region) < 2 {
			return errors.New("region_short")
		}
	}

	if city, ok := fields["city"].(string); ok {
		if len(city) < 2 {
			return errors.New("city_short")
		}
	}

	if street, ok := fields["street_address"].(string); ok {
		if len(street) < 5 {
			return errors.New("street_short")
		}
	}

	return nil
}

func ValidateBrand(name string) error {
	if len(strings.TrimSpace(name)) < 3 {
		return errors.New("name_short")
	}
	return nil
}
