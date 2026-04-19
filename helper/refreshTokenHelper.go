package helper

import (
	"errors"
	"fazo_api/config"
	"fazo_api/models"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func RefreshAccessToken(refreshToken string) (string, error) {
	token, err := jwt.Parse(refreshToken, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected_short")
		}
		return []byte(os.Getenv("SECRET")), nil
	})

	if err != nil || !token.Valid {
		return "", errors.New("")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", errors.New("refresh_invalid")
	}

	if claims["type"] != "refresh" {
		return "", errors.New("refresh_short")
	}

	exp, ok := claims["exp"].(float64)
	if !ok || time.Now().Unix() > int64(exp) {
		return "", errors.New("refresh_expired")
	}

	sub, ok := claims["sub"].(float64)
	if !ok {
		return "", errors.New("sub_short")
	}
	userID := uint(sub)

	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		return "", errors.New("user_found")
	}

	return GenerateAccessToken(user.ID)
}
