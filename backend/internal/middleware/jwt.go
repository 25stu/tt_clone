package jwtmw

import (
	"strings"

	"feedsystem_new/internal/auth"
	apphttp "feedsystem_new/internal/response"
	"github.com/gin-gonic/gin"
)

func Auth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			apphttp.Unauthorized(c, "AUTH_MISSING_TOKEN", "missing bearer token")
			c.Abort()
			return
		}

		token := strings.TrimPrefix(header, "Bearer ")
		claims, err := auth.Parse(secret, token)
		if err != nil {
			apphttp.Unauthorized(c, "AUTH_INVALID_TOKEN", "invalid token")
			c.Abort()
			return
		}

		c.Set("account_id", claims.AccountID)
		c.Set("username", claims.Username)
		// 继续执行下一个handler
		c.Next()
		// 后面的代码是最后执行的 处理完业务逻辑后执行的
	}
}
