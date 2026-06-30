package middleware

import (
	"strconv"
	"strings"

	"gofood-takeout/internal/config"
	"gofood-takeout/pkg/jwt"
	"gofood-takeout/pkg/response"

	"github.com/gin-gonic/gin"
)

func JWTAdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenStr := getTokenFromRequest(c, config.C.JWT.AdminTokenName)
		if tokenStr == "" {
			response.Unauthorized(c, "未登录")
			return
		}
		claims, err := jwt.ParseToken(config.C.JWT.AdminSecretKey, tokenStr)
		if err != nil {
			response.Unauthorized(c, "登录已过期")
			return
		}
		empID, _ := strconv.ParseInt(claims["empId"].(string), 10, 64)
		c.Set("currentId", empID)
		c.Next()
	}
}

func JWTUserMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenStr := getTokenFromRequest(c, config.C.JWT.UserTokenName)
		if tokenStr == "" {
			response.Unauthorized(c, "用户未登录")
			return
		}
		claims, err := jwt.ParseToken(config.C.JWT.UserSecretKey, tokenStr)
		if err != nil {
			response.Unauthorized(c, "登录已过期")
			return
		}
		userID, _ := strconv.ParseInt(claims["userId"].(string), 10, 64)
		c.Set("currentUserId", userID)
		c.Next()
	}
}

func getTokenFromRequest(c *gin.Context, legacyHeader string) string {
	authHeader := c.GetHeader("Authorization")
	if strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
		return strings.TrimSpace(authHeader[7:])
	}
	return c.GetHeader(legacyHeader)
}
