package middleware

import (
	"fazo_api/config"
	"fazo_api/models"
	"fazo_api/translate"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		tokenString, err := ctx.Cookie("Authorization")

		token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
			return []byte(os.Getenv("SECRET")), nil
		})

		if err != nil || !token.Valid {
			ctx.JSON(http.StatusUnauthorized, gin.H{
				"error": translate.T(ctx, "token_invalid"),
			})
			ctx.Abort()
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok || claims["type"] != "access" {
			ctx.JSON(http.StatusUnauthorized, gin.H{
				"error": translate.T(ctx, "access_short"),
			})
		}

		userID := uint(claims["sub"].(float64))

		var user models.User
		if err := config.DB.First(&user, userID).Error; err != nil {
			ctx.JSON(http.StatusUnauthorized, gin.H{
				"error": translate.T(ctx, "user_not_fount"),
			})
			ctx.Abort()
			return
		}

		ctx.Set("user", user)

		ctx.Next()
	}
}
