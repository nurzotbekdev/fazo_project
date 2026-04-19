package middleware

import (
	"fazo_api/models"
	"fazo_api/translate"
	"net/http"

	"github.com/gin-gonic/gin"
)

func AdminOnly() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		userInterface, exists := ctx.Get("user")
		if !exists {
			ctx.JSON(http.StatusUnauthorized, gin.H{
				"error": translate.T(ctx, "user_found"),
			})
			ctx.Abort()
			return
		}

		user := userInterface.(models.User)

		if user.Role != "admin" {
			ctx.JSON(http.StatusForbidden, gin.H{
				"error": translate.T(ctx, "admin_show"),
			})
			ctx.Abort()
			return
		}

		ctx.Next()
	}
}
