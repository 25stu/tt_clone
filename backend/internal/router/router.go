package router

import (
	"feedsystem_new/internal/account"
	jwtmw "feedsystem_new/internal/middleware"

	"github.com/gin-gonic/gin"
)

func NewRouter(accountHandler *account.Handler, jwtSecret string) *gin.Engine {
	r := gin.Default()

	accountGroup := r.Group("/account")
	{
		accountGroup.POST("/register", accountHandler.Register)
		accountGroup.POST("/login", accountHandler.Login)
	}

	protected := accountGroup.Group("")
	protected.Use(jwtmw.Auth(jwtSecret))
	{
		protected.POST("/logout", accountHandler.Logout)
	}

	return r
}
