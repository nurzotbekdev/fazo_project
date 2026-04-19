package translate

import (
	"strings"

	"github.com/gin-gonic/gin"
)

func T(ctx *gin.Context, key string) string {
	lang := ctx.GetHeader("Accept-Language")

	if lang == "" {
		lang = ctx.Query("lang")
	}

	lang = strings.ToLower(strings.Split(lang, "-")[0])

	switch lang {
	case "uz":
		if val, ok := UZ[key]; ok {
			return val
		}
	case "en":
		if val, ok := EN[key]; ok {
			return val
		}
	}
	return key
}
