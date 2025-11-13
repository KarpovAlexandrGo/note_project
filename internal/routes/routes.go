package routes

import (
	"auth/internal/handler"

	"github.com/gin-gonic/gin"
)

func SetupRouter(h *handler.Handler) *gin.Engine {

	router := gin.Default()

	auth := router.Group("/auth")
	{
		auth.POST("/register", h.RegisterUser)
		auth.POST("login", h.LoginUser)

		auth.GET("/user", h.GetUserInfo)
		auth.PUT("/user", h.UpdateUser)
		auth.DELETE("/user", h.DeleteUser)
	}

	return router
}
